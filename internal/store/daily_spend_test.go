package store

import (
	"fmt"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
)

func TestDailySpend(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "daily"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Date(2026, 1, 4, 8, 0, 0, 0, time.FixedZone("east", 8*3600))
	day := Today(now).From
	anchor := insight.Event{ID: "yesterday", At: day - 1, Session: "a", Response: "p", Known: true, Input: 999999}
	events := []insight.Event{anchor,
		{ID: "today", At: day, Parent: "p", Status: 502, Purpose: "title", Known: true, Input: 100, Output: 5, Cached: 90, Priced: true, Cost: 1},
		{ID: "sub", At: now.UnixMilli(), Session: "sub", Provider: -2, Known: true, Input: 6000, Priced: true, Cost: 99, Purpose: "ordinary"},
		{ID: "orphan", At: day + 1, Known: true, Priced: true},
		{ID: "missing", At: day + 2, Priced: true, Cost: 10},
		{ID: "future", At: now.UnixMilli() + 1, Session: "later", Known: true, Input: 10000},
		{ID: "relay", At: day, RelayOnly: true},
		{ID: "local", At: day, Path: "local"},
		{ID: "demo", At: day, Model: "example/test/0/0/seiko-check"}}
	for i := range 1100 {
		events = append(events, insight.Event{ID: fmt.Sprint(i), At: day + int64(i), Session: fmt.Sprint(i % 10), Known: true, Input: 1, Purpose: "ordinary"})
	}
	if err = db.write(events); err != nil {
		t.Fatal(err)
	}
	key := insight.SessionKey(&anchor)
	if err = db.RenameSession(key, "project"); err != nil {
		t.Fatal(err)
	}
	home, err := db.HomeActivity(0, 0, now)
	if err != nil {
		t.Fatal(err)
	}
	d, err := db.DailySpend(now, home.Snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if x := d.Totals; x.Requests != 1104 || x.Known != 1103 || x.Subscription != 1 || x.Input+x.Output != 7205 || x.Priced != 2 || x.Cost != 1 || d.Unassigned.Totals.Requests != 2 {
		t.Fatal(d.Totals)
	}
	if len(d.Sessions.Tokens) != 5 || len(d.Sessions.Cost) != 1 || d.Sessions.Count != 12 || d.Sessions.Tokens[0].PeakID != "sub" || d.Sessions.Cost[0].Kind != key || d.Names[key] != "project" || d.Purposes.Cost[0].Kind != "title" {
		t.Fatal(d)
	}
	if err = db.write([]insight.Event{{ID: "late", At: day, Response: "p", Session: "other"}}); err != nil {
		t.Fatal(err)
	}
	if old, err := db.DailySpend(now, d.Snapshot); err != nil || !reflect.DeepEqual(d, old) {
		t.Fatal("snapshot drift", err)
	}
	if changed, err := db.DailySpend(now, d.Snapshot+1); err != nil || changed.Unassigned.Totals.Requests != 3 {
		t.Fatal(changed, err)
	}
	if empty, err := db.DailySpend(now, 0); err != nil || empty.Totals.Requests != 0 {
		t.Fatal(empty, err)
	}
}
