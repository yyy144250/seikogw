package store

import (
	"fmt"
	"github.com/google/uuid"
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/trace"
	"path/filepath"
	"testing"
	"time"
)

func TestActivity(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "calls.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	day := Today(time.Date(2025, 3, 9, 9, 0, 0, 0, loc))
	if day.Until-day.From != 82800000 {
		t.Fatal(day)
	}
	a, b := uuid.NewString(), uuid.NewString()
	if err = db.LinkProject(a, "repo", fmt.Sprintf("%040d", 1)); err != nil {
		t.Fatal(err)
	}
	events := []insight.Event{
		{ID: "old", At: day.From, Client: "codex", Task: insight.Task{ID: a, Name: "same"}, Attempts: 2, Wire: &trace.Trace{Attempts: []trace.Attempt{{}, {Fallback: true}}}, Status: 200, Known: true, Input: 100, Priced: true, Cost: .5, CacheReported: true},
		{ID: "shared", At: day.From, Status: 200, Failure: "stream", Attempts: 3},
		{ID: "tomorrow", At: day.Until},
	}
	for i := range 1010 {
		events = append(events, insight.Event{ID: fmt.Sprint(i), At: day.From + 1, Client: "claude", Task: insight.Task{ID: b, Name: "same"}, Provider: -2, Status: 200})
	}
	if err = db.write(events); err != nil {
		t.Fatal(err)
	}
	read := func(q ActivityQuery) ActivityPage {
		t.Helper()
		p, e := db.Activity(q)
		if e != nil {
			t.Fatal(e)
		}
		return p
	}
	p := read(day)
	if p.Count != 1012 || p.Successful != 1011 || p.Failures != 1 || p.Totals.Subscription != 1010 || p.Totals.Priced != 1 || p.Totals.Known != 1 || p.Totals.ReadReported != 1 || p.Totals.WriteReported != 0 || p.Fallbacks != 1 || p.Attempts != 5 || p.Unclassified != 2 || p.HighestID != "old" {
		t.Fatal(p.Totals)
	}
	if err = db.write([]insight.Event{{ID: "new", At: day.From + 1}}); err != nil {
		t.Fatal(err)
	}
	day.Snapshot = p.Snapshot
	day.Offset = 1010
	if v := read(day); v.Count != 1012 || len(v.Rows) != 2 || v.Rows[1].ID != "old" {
		t.Fatal(v.Count)
	}
	for _, q := range []ActivityQuery{{ID: "old"}, {Task: a}, {Project: "repo"}, {Client: "codex"}} {
		if v := read(q); v.Count != 1 || v.Rows[0].ID != "old" || v.Rows[0].Project != "repo" {
			t.Fatal(v)
		}
	}
	if v := read(ActivityQuery{Task: b, Offset: 1000}); v.Count != 1010 || len(v.Rows) != 10 || v.Totals.Subscription != 1010 {
		t.Fatal("truncated review", v.Count)
	}
	if v := read(ActivityQuery{Shared: true, Outcome: "failure"}); v.Count != 1 || v.Rows[0].ID != "shared" {
		t.Fatal(v)
	}
	if _, e := db.Activity(ActivityQuery{Offset: -1}); e == nil {
		t.Fatal("invalid offset")
	}
}
