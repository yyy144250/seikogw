package store

import (
	"github.com/google/uuid"
	"github.com/yyy144250/seikogw/internal/insight"
	"path/filepath"
	"testing"
)

func TestSessionProjectSnapshot(t *testing.T) {
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	db, err := Open(filepath.Join(t.TempDir(), "local"))
	check(err)
	defer db.Close()
	task := uuid.NewString()
	check(db.write([]insight.Event{
		{ID: "one", At: 1, Session: "same", Client: "codex-login", Status: 200, Known: true, Input: 100, CacheReported: true, Cached: 80, FirstMS: 5, Provider: -2, Tools: []insight.Tool{{ID: "tool", Result: "ok"}}},
		{ID: "two", At: 2, Session: "same", Client: "codex-login", Status: 502, Known: true, Input: 150, Tools: []insight.Tool{{ID: "tool", Result: "ok"}}},
		{ID: "task", At: 3, Session: "same", Client: "codex-login", Task: insight.Task{ID: task}},
		{ID: "remote", At: 4, Session: "same", Client: "codex-login", OriginDevice: "remote"},
		{ID: "builtin", At: 5, Session: "same", Client: "codex-login", CodexBuiltin: true},
	}))
	label, err := db.ProjectIdentity("demo", "demo-repo")
	check(err)
	id := label[len(label)-12:]
	list, err := db.Sessions(SessionQuery{Request: "one"})
	check(err)
	key := list.Rows[0].Key
	review := func() SessionReview { v, err := db.SessionReview(key, 0); check(err); return v }
	r := review()
	if r.Totals.Requests != 2 || r.Carried != 1 || r.PeakID != "two" || r.MeanFirst != 5 || r.InputEnd != 150 || r.Totals.Cached != 80 {
		t.Fatal(r)
	}
	check(db.LinkSession(key, list.Snapshot, r.Revision, id))
	if db.LinkSession(key, list.Snapshot, r.Revision, "") == nil {
		t.Fatal("stale preview accepted")
	}
	check(db.write([]insight.Event{{ID: "future", At: 6, Client: "codex-login", Session: "same"}}))
	page, err := db.Activity(ActivityQuery{ProjectID: id})
	check(err)
	if page.Count != 2 || page.Rows[0].ProjectSource != "session" {
		t.Fatal(page)
	}
	calls, err := db.Recent(10, 10)
	check(err)
	if len(calls) != 6 || calls[5].Project != label {
		t.Fatal(calls)
	}
	byName, err := db.Sessions(SessionQuery{Project: "demo"})
	check(err)
	if byName.Total != 1 || byName.Rows[0].Count != 3 {
		t.Fatal(byName)
	}
	check(db.LinkProject(task, label, ""))
	fixed, err := db.Sessions(SessionQuery{Request: "task"})
	check(err)
	protected, err := db.SessionReview(fixed.Rows[0].Key, 0)
	check(err)
	if protected.Protected != 1 || db.LinkSession(fixed.Rows[0].Key, fixed.Snapshot, protected.Revision, id) == nil {
		t.Fatal("protected task link")
	}
	check(db.LinkSession(key, byName.Snapshot, review().Revision, ""))
	page, err = db.Activity(ActivityQuery{ProjectID: id})
	check(err)
	if page.Count != 1 || page.Rows[0].ID != "task" {
		t.Fatal(page)
	}
}
