package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
)

// Session index is an optional projection of the append-only journal. Construct
// it on demand in short transactions; no extra writes on the response path.
// A watermark lets the next view index only calls written since last open.
const sessionSchema = `
CREATE TABLE IF NOT EXISTS session_index (
 seq INTEGER PRIMARY KEY, id TEXT UNIQUE NOT NULL, at INTEGER, ended INTEGER,
 scope TEXT, sid TEXT, response TEXT, parent TEXT, client TEXT, model TEXT,
 task TEXT, launcher TEXT, attempts INTEGER, failed INTEGER, uncertain INTEGER,
 known INTEGER, tokens INTEGER, priced INTEGER, cost REAL
);
CREATE INDEX IF NOT EXISTS by_session ON session_index(sid,seq);
CREATE INDEX IF NOT EXISTS session_recent ON session_index(sid,at,seq) WHERE sid<>'';
CREATE INDEX IF NOT EXISTS session_busy ON session_index(ended,at) WHERE ended>at;
CREATE INDEX IF NOT EXISTS by_parent ON session_index(scope,parent) WHERE parent<>'';
CREATE INDEX IF NOT EXISTS by_response ON session_index(scope,response) WHERE response<>'';
CREATE TABLE IF NOT EXISTS session_names(sid TEXT PRIMARY KEY,name TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS session_cursor(slot INTEGER PRIMARY KEY,seq INTEGER NOT NULL);
INSERT OR IGNORE INTO session_cursor VALUES(1,0);`

func (s *Store) indexSessions(snapshot int64) (int64, error) {
	latest, err := s.ActivitySnapshot()
	if err != nil {
		return 0, err
	}
	if snapshot < 0 || snapshot > latest {
		return 0, errors.New("会话快照已失效，请刷新")
	}
	if snapshot == 0 {
		snapshot = latest
	}
	if _, err = s.db.Exec(sessionSchema); err != nil {
		return 0, err
	}
	var since int64
	if err = s.db.QueryRow("SELECT seq FROM session_cursor WHERE slot=1").Scan(&since); err != nil {
		return 0, err
	}
	for since < snapshot {
		next, err := s.sessionBatch(since, snapshot)
		if err != nil {
			return 0, err
		}
		since = next
	}
	return snapshot, nil
}

func (s *Store) sessionBatch(since, until int64) (int64, error) {
	rows, err := s.db.Query("SELECT rowid,event FROM calls WHERE rowid>? AND rowid<=? ORDER BY rowid LIMIT 500", since, until)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	args := make([][]any, 0, 500)
	next := since
	for rows.Next() {
		var raw []byte
		if err = rows.Scan(&next, &raw); err != nil {
			return 0, err
		}
		var e insight.Event
		if err = json.Unmarshal(raw, &e); err != nil {
			return 0, err
		}
		if !outlet(&e) || e.Session == "" && e.Response == "" && e.Parent == "" {
			continue
		}
		// Scope is derived solely from observed gateway context. A dedicated
		// task or launcher partitions evidence but never creates a session.
		scope, sid := insight.SessionIdentity(&e)
		var t metering.Totals
		t.Add(e)
		args = append(args, []any{next, e.ID, e.At, e.At + int64(e.DurationMS), scope, sid, e.Response, e.Parent, e.Client, e.Model, e.Task.ID, e.LauncherRevision, e.Attempts, e.Result() == "failure", e.Result() == "unknown", t.Known, t.Input + t.Output, t.Priced, t.Cost})
	}
	if err = rows.Err(); err != nil {
		return 0, err
	}
	if next == since {
		return 0, errors.New("会话索引已变化，请刷新")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	st, err := tx.Prepare("INSERT INTO session_index VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?) ON CONFLICT(seq) DO NOTHING")
	if err != nil {
		return 0, err
	}
	defer st.Close()
	for _, params := range args {
		if _, err = st.Exec(params...); err != nil {
			return 0, err
		}
	}
	if _, err = tx.Exec("UPDATE session_cursor SET seq=max(seq,?) WHERE slot=1", next); err != nil {
		return 0, err
	}
	return next, tx.Commit()
}

// Resolve parent edges at query time, not at insertion: a late parent or
// duplicate response changes the evidence. Follow unique same-scope parents
// back to an explicit session. Unanchored chains are not session identities.
// Every child has exactly one parent, so a cycle has no reachable anchor.
const sessionMembers = `WITH RECURSIVE members(seq,identity) AS (
 SELECT seq,sid FROM session_index WHERE sid=:sid AND sid<>'' AND seq<=:snapshot
` + sessionChildren

// Keep the scoped anchor above indexable by (sid,seq). Only a listing
// without a selected session needs to start from all session headers.
const allSessionMembers = `WITH RECURSIVE members(seq,identity) AS (
 SELECT seq,sid FROM session_index WHERE :sid='' AND seq<=:snapshot AND sid<>''
` + sessionChildren

const sessionChildren = ` UNION ALL
 SELECT child.seq,m.identity FROM members m
 JOIN session_index p ON p.seq=m.seq
 JOIN session_index child ON child.scope=p.scope AND child.parent=p.response
 WHERE child.parent<>'' AND child.sid='' AND child.seq<=:snapshot AND p.response<>''
 AND NOT EXISTS (SELECT 1 FROM session_index other WHERE other.scope=p.scope
 AND other.response<>'' AND other.response=p.response AND other.seq<>p.seq AND other.seq<=:snapshot)
) `

// Resolve only the page's unanchored chains, using the same snapshot as
// the history query. A duplicate response outside the page still disqualifies
// the edge. UNION (not UNION ALL) bounds the ancestor set even for cycles.
func (s *Store) resolveSessionParents(events []insight.Event, snapshot int64) error {
	slots := map[string]int{}
	var ids []string
	for i := range events {
		e := &events[i]
		if e.Session == "" && e.Parent != "" && outlet(e) {
			ids = append(ids, e.ID)
			slots[e.ID] = i
		}
	}
	if len(ids) == 0 {
		return nil
	}
	latest, err := s.ActivitySnapshot()
	if err != nil {
		return err
	}
	snapshot, err = s.indexSessions(min(latest, snapshot))
	if err != nil {
		return err
	}
	return s.sessionKeys(ids, snapshot, func(id, key string) {
		events[slots[id]].Session = key
	})
}

// Resolve an exact request before aggregating the session. In particular a
// request deep in a parent chain must not cause a scan of every other session.
func (s *Store) sessionKeys(ids []string, snapshot int64, set func(string, string)) error {
	raw, err := json.Marshal(ids)
	if err != nil {
		return err
	}
	rows, err := s.db.Query(`WITH RECURSIVE lineage(seq) AS (
 SELECT seq FROM session_index WHERE id IN (SELECT value FROM json_each(:ids)) AND seq<=:snapshot
 UNION
 SELECT p.seq FROM lineage l
 JOIN session_index child ON child.seq=l.seq
 JOIN session_index p ON p.scope=child.scope AND p.response=child.parent
 WHERE child.sid='' AND child.parent<>'' AND p.response<>'' AND p.seq<=:snapshot
 ), members(seq,identity) AS (
 SELECT seq,sid FROM session_index WHERE seq IN lineage AND sid<>''
`+sessionChildren+`
 SELECT i.id,m.identity FROM members m JOIN session_index i ON i.seq=m.seq
 WHERE i.id IN (SELECT value FROM json_each(:ids))`, sql.Named("ids", string(raw)), sql.Named("snapshot", snapshot))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, key string
		if err = rows.Scan(&id, &key); err != nil {
			return err
		}
		set(id, key)
	}
	return rows.Err()
}

// The default list only needs the newest 30 session identities before
// joining projects and summing every member. Read direct timestamps from
// a covering index, plus only parent chains with actual unanchored children.
const recentSessionMembers = `WITH RECURSIVE recent(identity,latest) AS (
 SELECT sid,max(at) FROM session_index INDEXED BY session_recent
 WHERE sid<>'' AND seq<=:snapshot GROUP BY sid
 UNION ALL
 SELECT m.identity,max(i.at) FROM (
   WITH RECURSIVE members(seq,identity) AS (
    SELECT DISTINCT p.seq,p.sid FROM session_index child
    CROSS JOIN session_index p ON p.scope=child.scope AND p.response=child.parent
    WHERE child.parent<>'' AND child.sid='' AND child.seq<=:snapshot
    AND p.response<>'' AND p.sid<>'' AND p.seq<=:snapshot
   ` + sessionChildren + `
   SELECT seq,identity FROM members
 ) m JOIN session_index i ON i.seq=m.seq
 WHERE i.sid='' GROUP BY m.identity
), page AS (
 SELECT identity,count(*) over() AS total FROM recent GROUP BY identity
 ORDER BY max(latest) DESC,identity LIMIT 30 OFFSET :pageOffset
), members(seq,identity) AS (
 SELECT seq,sid FROM session_index WHERE :sid='' AND sid IN (SELECT identity FROM page) AND seq<=:snapshot
` + sessionChildren

type SessionQuery struct {
	Key, Request, Search, Client, Model, Project string
	Issues                                       bool
	Snapshot                                     int64
	Offset                                       int
}

type SessionSummary struct {
	Key, Name, Client, Model, Project         string
	Start, End, Latest, Known, Tokens, Priced int64
	Count, Attempts, Failed, Uncertain        int
	Cost                                      float64
}
type SessionList struct {
	Snapshot int64
	Total    int
	Rows     []SessionSummary
}

// Keep any one task or launcher association ahead of a display label.
const sessionProject = ` LEFT JOIN project_links p ON p.task=coalesce(
 (SELECT task FROM project_links WHERE task=i.task),
 (SELECT task FROM project_links WHERE task='launcher:'||i.launcher),
 'session:'||i.id) `

func (s *Store) Sessions(q SessionQuery) (SessionList, error) {
	out := SessionList{Rows: []SessionSummary{}}
	if q.Offset < 0 || len(q.Search) > 512 {
		return out, errors.New("会话筛选无效")
	}
	var err error
	out.Snapshot, err = s.indexSessions(q.Snapshot)
	if err != nil {
		return out, err
	}
	// Model, project and issues select sessions, never slice their totals.
	if q.Request != "" && q.Key == "" {
		err = s.sessionKeys([]string{q.Request}, out.Snapshot, func(_, key string) { q.Key = key })
		if err != nil || q.Key == "" {
			return out, err
		}
	}
	members := sessionMembers
	total := "count(*) over()"
	var args []any
	if q.Key == "" {
		members = allSessionMembers
		if q.Client == "" && q.Search == "" && q.Model == "" && q.Project == "" && !q.Issues {
			members = recentSessionMembers
			total = "(SELECT total FROM page LIMIT 1)"
			args = append(args, sql.Named("pageOffset", q.Offset))
			q.Offset = 0
		}
	}
	sqlText := members + `
 SELECT m.identity,coalesce(n.name,''),i.client,
 CASE WHEN min(i.model)=max(i.model) THEN min(i.model) ELSE '多个模型' END,
 CASE WHEN count(p.project)=0 THEN '' WHEN count(p.project)=count(*) AND min(p.project)=max(p.project) THEN min(p.project) ELSE '多种归属' END,
 min(i.at),max(i.ended),max(i.at),sum(i.known),sum(i.tokens),sum(i.priced),
 count(*),sum(i.attempts),sum(i.failed),sum(i.uncertain),sum(i.cost),` + total + `
 FROM members m JOIN session_index i ON i.seq=m.seq
 LEFT JOIN session_names n ON n.sid=m.identity` + sessionProject + `
 WHERE (:client='' OR i.client=:client)
 AND (instr(lower(coalesce(n.name,'')),lower(:search)) OR instr(m.identity,lower(:search)))
 GROUP BY m.identity HAVING
 (:request='' OR max(i.id=:request)) AND
 (:model='' OR max(instr(lower(i.model),lower(:model)))) AND
 (:project='' OR max(instr(lower(p.project),lower(:project)))) AND
 (:issues=0 OR sum(i.failed+i.uncertain)>0)
 ORDER BY max(i.at) DESC,m.identity LIMIT 30 OFFSET :skip`
	args = append(args, sql.Named("snapshot", out.Snapshot), sql.Named("sid", q.Key),
		sql.Named("client", q.Client), sql.Named("search", strings.TrimSpace(q.Search)), sql.Named("request", q.Request),
		sql.Named("model", q.Model), sql.Named("project", q.Project), sql.Named("issues", q.Issues), sql.Named("skip", q.Offset))
	rows, err := s.db.Query(sqlText, args...)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var x SessionSummary
		if err = rows.Scan(&x.Key, &x.Name, &x.Client, &x.Model, &x.Project, &x.Start, &x.End, &x.Latest, &x.Known, &x.Tokens, &x.Priced, &x.Count, &x.Attempts, &x.Failed, &x.Uncertain, &x.Cost, &out.Total); err != nil {
			return out, err
		}
		out.Rows = append(out.Rows, x)
	}
	return out, rows.Err()
}

// Read a stable, bounded page ordered by observed start time. Load full
// payloads for 30 entries and one previous sample for boundary comparisons. The scope key is never sent to
// an upstream service.
func (s *Store) SessionCalls(key string, snapshot int64, offset int) ([]insight.Event, error) {
	if key == "" || offset < 0 {
		return nil, errors.New("会话参数无效")
	}
	snapshot, err := s.indexSessions(snapshot)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Query(sessionMembers+`
 SELECT c.event,`+projectFields+` FROM members m CROSS JOIN calls c ON c.rowid=m.seq `+projectJoin+`
 ORDER BY c.at DESC,c.rowid DESC LIMIT 31 OFFSET :skip`, sql.Named("snapshot", snapshot), sql.Named("sid", key), sql.Named("skip", offset))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	events := []insight.Event{}
	for rows.Next() {
		var e insight.Event
		var raw []byte
		var name, revision, id, source string
		if err = rows.Scan(&raw, &name, &revision, &id, &source); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(raw, &e); err != nil {
			return nil, err
		}
		e.Session = key // includes members proved by the parent chain
		e.Problem = e.Explain()
		e.Outcome = e.Result()
		e.Project, e.Revision, e.ProjectID, e.ProjectSource = name, revision, id, source
		events = append(events, e)
	}
	return events, rows.Err()
}

// RenameSession changes only a local display label. Empty resets the label.
func (s *Store) RenameSession(key, name string) error {
	name = strings.TrimSpace(name)
	if name != "" && !validProjectName(name) {
		return errors.New("请用 1–80 个字符，不含路径或控制字符")
	}
	sessions, err := s.Sessions(SessionQuery{Key: key})
	if err != nil {
		return err
	}
	if key == "" || len(sessions.Rows) != 1 {
		return errors.New("请刷新会话列表后重试")
	}
	if name == "" {
		_, err = s.db.Exec("DELETE FROM session_names WHERE sid=?", key)
	} else {
		_, err = s.db.Exec("INSERT INTO session_names VALUES(?,?) ON CONFLICT(sid) DO UPDATE SET name=excluded.name", key, name)
	}
	return err
}
