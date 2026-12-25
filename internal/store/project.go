package store

import (
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"errors"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
)

func projects(tx *sql.Tx) error {
	_, e := tx.Exec("CREATE TABLE project_links(task TEXT PRIMARY KEY, project TEXT NOT NULL, revision TEXT NOT NULL)")
	return e
}

var projectRevision = regexp.MustCompile("^[0-9a-f]{40}([0-9a-f]{24})?$")
var projectID = regexp.MustCompile("^[0-9a-f]{12}$")

// Project-related projections are applied only on read. A manual task link
// wins over a dedicated launch, never a free-form request field. Existing
// v11 basenames cannot contain '/', so no legacy row acquires an identity.
const projectJoin = ` LEFT JOIN (
 SELECT task,project,revision,
 CASE WHEN instr(project,' / ')>0 THEN substr(project,-12) ELSE '' END AS project_id,
 CASE WHEN instr(project,' / ')=0 THEN 'legacy'
      WHEN task LIKE 'session:%' THEN 'session'
      WHEN task LIKE 'launcher:%' THEN 'launcher' ELSE 'task' END AS source
 FROM project_links
) p ON p.task=coalesce(
 (SELECT task FROM project_links WHERE task=json_extract(c.event,'$.Task.ID')),
 (SELECT task FROM project_links WHERE task='launcher:'||json_extract(c.event,'$.LauncherRevision')),
 'session:'||c.id
) `

const projectFields = `coalesce(p.project,''),coalesce(p.revision,''),coalesce(p.project_id,''),coalesce(p.source,'')`

func validProjectName(name string) bool {
	return name != "" && name != "." && name != ".." && strings.TrimSpace(name) == name &&
		utf8.ValidString(name) && utf8.RuneCountInString(name) <= 80 &&
		!strings.ContainsAny(name, "/\\") && strings.IndexFunc(name, unicode.IsControl) < 0
}

// ProjectIdentity keeps the local locator out of SQL, including statement
// parameters. These optional registry tables do not change v11 project_links.
// The label is cached in project_links for older clients and renamed atomically.
func (s *Store) ProjectIdentity(name, locator string) (string, error) {
	if !validProjectName(name) || locator == "" {
		return "", errors.New("项目名须为 1–80 个字符，不能含路径分隔符或控制字符")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	if _, err = tx.Exec(`CREATE TABLE IF NOT EXISTS project_salt (
 id INTEGER PRIMARY KEY CHECK(id=1),salt BLOB NOT NULL);
 INSERT OR IGNORE INTO project_salt VALUES(1,randomblob(32));
 CREATE TABLE IF NOT EXISTS project_identities (
 locator BLOB PRIMARY KEY NOT NULL, short_id TEXT NOT NULL UNIQUE, name TEXT NOT NULL)`); err != nil {
		return "", err
	}
	var salt []byte
	if err = tx.QueryRow("SELECT salt FROM project_salt WHERE id=1").Scan(&salt); err != nil {
		return "", err
	}
	h := hmac.New(sha256.New, salt)
	h.Write([]byte(locator))
	var project string
	err = tx.QueryRow(`INSERT INTO project_identities VALUES (?,lower(hex(randomblob(6))),?)
 ON CONFLICT(locator) DO UPDATE SET locator=excluded.locator RETURNING name||' / '||short_id`, h.Sum(nil), name).Scan(&project)
	if err != nil {
		return "", err
	}
	if err = tx.Commit(); err != nil {
		return "", err
	}
	return project, nil
}

func (s *Store) RenameProject(id, name string) error {
	name = strings.TrimSpace(name)
	if !projectID.MatchString(id) || !validProjectName(name) {
		return errors.New("项目名须为 1–80 个字符，不能含路径分隔符或控制字符")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var label string
	if err = tx.QueryRow("UPDATE project_identities SET name=? WHERE short_id=? RETURNING name||' / '||short_id", name, id).Scan(&label); err != nil {
		return errors.New("无法更新项目，请刷新后重试")
	}
	if _, err = tx.Exec("UPDATE project_links SET project=? WHERE substr(project,-15)=' / '||?", label, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) LinkProject(task, project, revision string) error {
	key, launcher := strings.CutPrefix(task, "launcher:")
	if id, err := uuid.Parse(key); err != nil || key != id.String() {
		return errors.New("任务或启动器标识无效")
	}
	if project == "" && revision == "" {
		_, e := s.db.Exec("DELETE FROM project_links WHERE task=?", task)
		return e
	}
	name, id, identified := strings.Cut(project, " / ")
	if !validProjectName(name) || (revision != "" || !identified) && !projectRevision.MatchString(revision) || launcher && !identified {
		return errors.New("项目或提交编号无效")
	}
	// A concurrent rename may have changed the cached display name. Resolve
	// the selected ID within this write rather than trusting a stale label.
	if identified {
		if !projectID.MatchString(id) {
			return errors.New("项目编号无效")
		}
		res, err := s.db.Exec(`INSERT INTO project_links (task,project,revision)
 SELECT ?,name||' / '||short_id,? FROM project_identities WHERE short_id=?
 ON CONFLICT(task) DO UPDATE SET project=excluded.project,revision=excluded.revision`, task, revision, id)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil || n != 1 {
			return errors.New("请重新选择本机项目")
		}
		return nil
	}
	_, e := s.db.Exec("INSERT INTO project_links VALUES (?,?,?) ON CONFLICT(task) DO UPDATE SET project=excluded.project,revision=excluded.revision", task, project, revision)
	return e
}

// LinkedProject is also available before the first recorded call.
func (s *Store) LinkedProject(task string) (string, error) {
	var label string
	err := s.db.QueryRow("SELECT project FROM project_links WHERE task=?", task).Scan(&label)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return label, err
}

// ProjectOptions reads only the local registry for reports with their own
// aggregation. A legacy basename cannot identify a repository.
type ProjectOption struct{ Key, Label string }

func (s *Store) ProjectOptions() ([]ProjectOption, error) {
	out := []ProjectOption{}
	rows, err := s.db.Query("SELECT DISTINCT substr(project,-12),project FROM project_links WHERE instr(project,' / ')>0 ORDER BY project")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var p ProjectOption
		if err = rows.Scan(&p.Key, &p.Label); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
