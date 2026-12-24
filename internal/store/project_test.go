package store

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/yyy144250/seikogw/internal/insight"
)

func TestProjectAttribution(t *testing.T) {
	path := filepath.Join(t.TempDir(), "projects.db")
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	db, err := Open(path)
	check(err)
	task, legacy, launcher := uuid.NewString(), uuid.NewString(), uuid.NewString()
	head := strings.Repeat("d", 40)
	check(db.LinkProject(legacy, "same", head))
	check(db.write([]insight.Event{
		{ID: "t", Task: insight.Task{ID: task}, LauncherRevision: launcher},
		{ID: "a", LauncherRevision: launcher},
		{ID: "other", LauncherRevision: uuid.NewString()},
		{ID: "old", Task: insight.Task{ID: legacy}},
	}))
	query := func(q ActivityQuery, n int) insight.Event {
		t.Helper()
		p, err := db.Activity(q)
		if err != nil || p.Count != n {
			t.Fatalf("%+v %v %d", q, err, p.Count)
		}
		return p.Rows[0]
	}
	if old := query(ActivityQuery{ID: "old"}, 1); old.ProjectID != "" || old.ProjectSource != "legacy" {
		t.Fatal(old)
	}
	const private = "/local/data/private-user-folder/checkout/.git"
	a, err := db.ProjectIdentity("same", private)
	check(err)
	b, err := db.ProjectIdentity("same", private+"-clone")
	check(err)
	if a == b {
		t.Fatal("same-name clones merged")
	}
	check(db.LinkProject("launcher:"+launcher, a, head))
	check(db.LinkProject(task, b, ""))
	options, err := db.ProjectOptions()
	check(err)
	if len(options) != 2 || options[0].Key == options[1].Key {
		t.Fatal(options)
	}
	bound := query(ActivityQuery{ID: "a"}, 1)
	if bound.ProjectSource != "launcher" || len(bound.ProjectID) != 12 || bound.Project != a || bound.Revision != head {
		t.Fatal(bound)
	}
	if e := query(ActivityQuery{ID: "t"}, 1); e.ProjectSource != "task" || e.Project != b || e.Revision != "" {
		t.Fatal(e)
	}
	query(ActivityQuery{Unassigned: true}, 2)
	query(ActivityQuery{ProjectID: bound.ProjectID}, 1)
	_, err = db.db.Exec("CREATE TRIGGER no_rename BEFORE UPDATE ON project_links BEGIN SELECT RAISE(ABORT,'fixture'); END")
	check(err)
	if db.RenameProject(bound.ProjectID, "false success") == nil {
		t.Fatal("rename should roll back")
	}
	_, err = db.db.Exec("DROP TRIGGER no_rename")
	check(err)
	if current, err := db.ProjectIdentity("same", private); err != nil || current != a {
		t.Fatal(current, err)
	}
	check(db.RenameProject(bound.ProjectID, "重命名"))
	check(db.Close())
	raw, err := os.ReadFile(path)
	check(err)
	if bytes.Contains(raw, []byte("private-user-folder")) {
		t.Fatal("private locator in database")
	}
	db, err = Open(path)
	check(err)
	defer db.Close()
	renamed, err := db.ProjectIdentity("same", private)
	check(err)
	if renamed != "重命名 / "+bound.ProjectID {
		t.Fatal(renamed)
	}
	check(db.LinkProject(task, a, head)) // stale display name
	if current, err := db.LinkedProject(task); err != nil || current != renamed {
		t.Fatal(current, err)
	}
	query(ActivityQuery{ProjectID: bound.ProjectID}, 2)
	check(db.LinkProject(task, "", ""))
	if e := query(ActivityQuery{ID: "t"}, 1); e.ProjectSource != "launcher" || e.Project != renamed {
		t.Fatal(e)
	}
	check(db.LinkProject("launcher:"+launcher, "", ""))
	query(ActivityQuery{Unassigned: true}, 4)
	for _, invalid := range []string{"/tmp/name", "a / 0123456789ab", "a\nb", strings.Repeat("x", 81)} {
		if db.RenameProject(bound.ProjectID, invalid) == nil || db.LinkProject(task, invalid, head) == nil {
			t.Fatal("accepted invalid link")
		}
	}
}
