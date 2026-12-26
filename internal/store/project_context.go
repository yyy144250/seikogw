package store

import (
	"cmp"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"

	"github.com/yyy144250/seikogw/internal/insight"
)

// Requests counts only project calls with a proved session. Measured includes
// Legacy. Each advice kind counts sessions once, so their counts can overlap.
type ProjectContext struct {
	Sessions, Requests, MissingSession int
	Measured, Legacy, Invalid          int
	PartialSessions, Advised           int
	Carry, Spike, Recurring            int
	Examples                           []ProjectContextExample
}

// At is the last selected start. RequestID points to the evidence, which may
// be earlier. Partial means the session also has calls outside this slice.
// Bytes is observed repeated output or net growth, never a savings estimate.
type ProjectContextExample struct {
	RequestID, Kind, Target, State string
	At, Bytes                      int64
	Count, Requests                int
	Partial                        bool
}

// Trace only selected rows back to candidate session headers. Expand those
// sessions with the same uniqueness and snapshot rules as SessionReview.
// The other rows supply timing and gaps only. Unresolved calls also need
// outlet filtering because session_index omits local and relay traffic.
const projectContextRows = `WITH RECURSIVE selected(seq) AS MATERIALIZED (
 SELECT c.rowid FROM calls c ` + projectJoin + `
 WHERE c.at>=:from AND c.at<:until AND c.rowid<=:snapshot AND p.project_id=:project
), lineage(seq) AS (
 SELECT seq FROM selected
 UNION
 -- Two candidates already make a parent ambiguous. Avoid expanding
 -- every duplicate against every child that references that response.
 SELECT (SELECT min(seq) FROM (
   SELECT p.seq FROM session_index p
   WHERE p.scope=child.scope AND p.response=child.parent
     AND p.response<>'' AND p.seq<=:snapshot LIMIT 2
 ) HAVING count(*)=1)
 FROM lineage l JOIN session_index child ON child.seq=l.seq
 WHERE child.sid='' AND child.parent<>''
), members(seq,identity) AS (
 SELECT seq,sid FROM session_index WHERE seq<=:snapshot AND sid<>'' AND sid IN
 (SELECT sid FROM session_index WHERE seq IN lineage AND sid<>'')
` + sessionChildren + `, timeline AS (
 SELECT m.identity,i.seq,i.at,i.ended FROM members m CROSS JOIN session_index i ON i.seq=m.seq
 UNION ALL
 SELECT '',seq,0,0 FROM selected WHERE seq NOT IN (SELECT seq FROM members)
)
SELECT t.identity,t.at,t.ended,c.event FROM timeline t
LEFT JOIN calls c ON c.rowid=CASE WHEN t.seq IN selected THEN t.seq END
ORDER BY t.identity,t.at,t.seq`

func (s *Store) projectContext(id string, from, until, snapshot int64) (ProjectContext, error) {
	out := ProjectContext{Examples: []ProjectContextExample{}}
	if !projectID.MatchString(id) || from < 0 || until <= from || snapshot < 0 {
		return out, errors.New("请选择有效项目和时间范围")
	}
	if snapshot == 0 {
		return out, nil
	}
	if _, err := s.indexSessions(snapshot); err != nil {
		return out, err
	}
	rows, err := s.db.Query(projectContextRows, sql.Named("project", id),
		sql.Named("from", from), sql.Named("until", until), sql.Named("snapshot", snapshot))
	if err != nil {
		return out, err
	}
	defer rows.Close()
	var key string
	var group projectContextGroup
	for rows.Next() {
		var sid string
		var at, ended int64
		var raw []byte
		if err = rows.Scan(&sid, &at, &ended, &raw); err != nil {
			return ProjectContext{}, err
		}
		if sid != key {
			out.collect(&group)
			key, group = sid, projectContextGroup{}
		}
		if raw == nil {
			// Keep adjacent comparisons from bridging a different project,
			// and disqualify overlapping steps at either time boundary.
			group.sequence.Observe(at, float64(ended-at), nil)
			group.ids = append(group.ids, "")
			group.partial = true
			continue
		}
		var e insight.Event
		if err = json.Unmarshal(raw, &e); err != nil {
			return ProjectContext{}, err
		}
		if sid == "" {
			if outlet(&e) {
				out.MissingSession++
			}
			continue
		}
		before := group.profile.Recurring()
		group.add(&e)
		group.ids = append(group.ids, e.ID)
		group.latest = e.At
		// Only a hit can establish or strengthen a recurring pattern.
		if p := group.profile.Recurring(); p != nil && (before == nil || *before != *p) {
			group.patternID = e.ID
		}
	}
	if err = rows.Err(); err != nil {
		return ProjectContext{}, err
	}
	out.collect(&group)
	return out, nil
}

type projectContextGroup struct {
	sessionEvidence
	ids       []string // one per sequence position, including gaps
	patternID string
	latest    int64
	partial   bool
}

func (out *ProjectContext) collect(g *projectContextGroup) {
	if g.profile.Requests == 0 {
		return
	}
	r := g.context(g.carriage.report())
	out.Sessions++
	out.Requests += r.Requests
	out.Measured += r.Measured
	out.Invalid += r.Invalid
	out.Legacy += r.Legacy
	if g.partial {
		out.PartialSessions++
	}
	if len(r.Coach) == 0 {
		return
	}
	out.Advised++
	for _, a := range r.Coach {
		switch a.Kind {
		case "carry":
			out.Carry++
		case "spike":
			out.Spike++
		case "recurring":
			out.Recurring++
		}
	}
	a := r.Coach[0]
	ex := ProjectContextExample{Kind: a.Kind, Target: a.Target, At: g.latest, Requests: r.Requests, Partial: g.partial}
	switch a.Kind {
	case "carry":
		t := r.Repeated[a.Carrier]
		ex.RequestID, ex.Bytes, ex.Count = t.RepeatID, t.RepeatedBytes, t.Repeats
	case "spike":
		s := r.Growth.Spike
		ex.RequestID, ex.Bytes, ex.State = g.ids[s.Index-1], int64(s.Delta), s.State
	case "recurring":
		ex.RequestID, ex.Count = g.patternID, r.Pattern.Hits
	}
	const limit = 5
	i, _ := slices.BinarySearchFunc(out.Examples, ex, func(a, b ProjectContextExample) int {
		return cmp.Or(cmp.Compare(b.At, a.At), cmp.Compare(a.RequestID, b.RequestID))
	})
	if i < limit {
		out.Examples = slices.Insert(out.Examples, i, ex)
		out.Examples = out.Examples[:min(len(out.Examples), limit)]
	}
}

// ProjectContext only expands session evidence when the user asks for it.
func (s *Store) ProjectContext(q ProjectSelection) (ProjectContext, error) {
	if err := s.validateProject(q); err != nil {
		return ProjectContext{}, err
	}
	return s.projectContext(q.Key, q.Period.From, q.Period.Until, q.Snapshot)
}
