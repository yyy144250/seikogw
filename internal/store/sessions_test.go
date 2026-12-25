package store

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/yyy144250/seikogw/internal/insight"
)

func TestSessionEvidence(t *testing.T) {
	p := filepath.Join(t.TempDir(), "history")
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	db, err := Open(p)
	check(err)
	xs := []insight.Event{
		{ID: "leaf", Client: "codex", At: 400000000, Parent: "child", Status: 200, Known: true, Input: 20, Attempts: 1},
		{ID: "child", Client: "codex", At: 5, Parent: "root", Response: "child", Status: 502, Attempts: 2},
		{ID: "cycle1", Client: "codex", At: 6, Parent: "cycle2", Response: "cycle1"},
		{ID: "cycle2", Client: "codex", At: 7, Parent: "cycle1", Response: "cycle2"},
		{ID: "isolated", Client: "codex", At: 8, Response: "unique"},
		{ID: "different", Client: "codex", At: 9, Session: "A", OriginDevice: "other", Response: "root"},
		{ID: "new", Client: "codex", At: 10, Session: "A", LauncherRevision: "new"},
		{ID: "builtin", Client: "codex", At: 11, Session: "A", CodexBuiltin: true},
		{ID: "task", Client: "codex", At: 12, Session: "A", Task: insight.Task{ID: "task"}},
		{ID: "other", Client: "other", At: 13, Session: "A"},
	}
	for i := range 1010 {
		xs = append(xs, insight.Event{ID: fmt.Sprint(i), At: int64(i + 20), Client: "codex", Session: "B"})
	}
	check(db.write(xs))
	before, err := db.Sessions(SessionQuery{})
	check(err)
	if before.Total != 6 {
		t.Fatal(before)
	}
	check(db.Close())
	db, err = Open(p)
	check(err)
	defer db.Close()
	check(db.write([]insight.Event{{ID: "root", At: 1, Client: "codex", Session: "A", Response: "root", Model: "M", Status: 200, Attempts: 1}}))
	result, err := db.Sessions(SessionQuery{Request: "leaf", Model: "m", Issues: true})
	check(err)
	if result.Total != 1 || result.Rows[0].Count != 3 || result.Rows[0].Failed != 1 || result.Rows[0].Attempts != 4 || result.Rows[0].Tokens != 20 {
		t.Fatal(result)
	}
	key := result.Rows[0].Key
	old, err := db.SessionCalls(key, before.Snapshot, 0)
	check(err)
	if len(old) != 0 {
		t.Fatal(old)
	}
	check(db.write([]insight.Event{{ID: "duplicate", At: 3, Client: "codex", Response: "root"}}))
	ambiguous, err := db.Sessions(SessionQuery{Request: "leaf"})
	check(err)
	if ambiguous.Total != 0 {
		t.Fatal(ambiguous)
	}
	fixed, err := db.SessionCalls(key, result.Snapshot, 0)
	check(err)
	if len(fixed) != 3 || fixed[0].ID != "leaf" || fixed[2].ID != "root" {
		t.Fatal(fixed)
	}
	boundary, err := db.SessionCalls(before.Rows[0].Key, before.Snapshot, 0)
	check(err)
	following, err := db.SessionCalls(before.Rows[0].Key, before.Snapshot, 30)
	check(err)
	if len(boundary) != 31 || len(following) != 31 || following[0].ID != boundary[30].ID {
		t.Fatal("missing adjacent sample across page boundary")
	}
	older, err := db.SessionCalls(before.Rows[0].Key, before.Snapshot, 1000)
	check(err)
	if len(older) != 10 {
		t.Fatal(len(older))
	}
}
func BenchmarkSessions(b *testing.B) {
	for _, n := range []int{1000, 10000, 100000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			db, err := Open(filepath.Join(b.TempDir(), "sessions"))
			if err != nil {
				b.Fatal(err)
			}
			defer db.Close()
			for k := 0; k < n; k += 500 {
				batch := make([]insight.Event, 500)
				for i := range batch {
					j := i + k
					batch[i] = insight.Event{ID: fmt.Sprint(j), Session: fmt.Sprint(j / 50), Response: fmt.Sprint(j), Client: "codex", At: int64(j), Status: 200}
				}
				if err = db.write(batch); err != nil {
					b.Fatal(err)
				}
			}
			if _, err = db.indexSessions(0); err != nil {
				b.Fatal(err)
			}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				list, err := db.Sessions(SessionQuery{})
				if err != nil || list.Total != n/50 {
					b.Fatal(err, list.Total)
				}
				if rows, err := db.SessionCalls(list.Rows[0].Key, list.Snapshot, 0); err != nil || len(rows) != 31 {
					b.Fatal(err, len(rows))
				}
			}
		})
	}
}

func TestSessionLabels(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "local"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = db.write([]insight.Event{{ID: "1", Client: "codex-login", At: 10, Session: "hash", Provider: -2, Known: true, Input: 300, Priced: true, Cost: 23, Status: 200}, {ID: "2", Client: "codex-login", At: 11, Session: "hash", Model: "gpt", Status: 502}, {ID: "3", Client: "workbuddy", At: 12, Session: "hash", Status: 200}}); err != nil {
		t.Fatal(err)
	}
	first, err := db.Sessions(SessionQuery{Client: "codex-login"})
	if err != nil || first.Total != 1 {
		t.Fatal(first, err)
	}
	k := first.Rows[0].Key
	if db.RenameSession(k, "/private/local") == nil || db.RenameSession("fake", "a") == nil {
		t.Fatal("invalid rename accepted")
	}
	if err = db.RenameSession(k, "桌面接入"); err != nil {
		t.Fatal(err)
	}
	list, err := db.Sessions(SessionQuery{Search: "接入", Model: "GPT", Issues: true})
	if err != nil || list.Total != 1 || list.Rows[0].Count != 2 || list.Rows[0].Priced != 0 || list.Rows[0].Known != 1 {
		t.Fatal(list, err)
	}
	if err = db.RenameSession(k, ""); err != nil {
		t.Fatal(err)
	}
	list, err = db.Sessions(SessionQuery{Search: k[:12]})
	if err != nil || list.Total != 1 || list.Rows[0].Name != "" {
		t.Fatal(list, err)
	}
}
