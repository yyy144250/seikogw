package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/brief"
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/store"
)

// An interrupted call can still be the highest priced entry. Its session
// continues on a subscription and carries one result twice. No live provider.
func TestTraceCostJourney(t *testing.T) {
	t.Setenv("SEIKOGW_DB_PATH", filepath.Join(t.TempDir(), "journey.db"))
	now := time.Date(2026, 3, 9, 12, 0, 0, 0, time.Local)
	db, err := openStore()
	if err != nil {
		t.Fatal(err)
	}
	j := db.Journal()
	failure := insight.Event{At: now.UnixMilli() - 5000, DurationMS: 100, ID: "private-failure", Client: "codex", Session: "private-session", Purpose: "ordinary", Status: 502, Attempts: 2, Known: true, Input: 200, Cached: 100, Output: 10, Priced: true, Price: insight.Price{Input: 10, Cache: 1, Output: 20}, Cost: 0.0013}
	j.Record(failure)
	tool := insight.Event{At: failure.At + 1000, DurationMS: 100, ID: "private-proposal", Client: failure.Client, Session: failure.Session, Purpose: "ordinary", Status: 200, Attempts: 1, Generation: insight.GenTools, StreamEnd: insight.Completed, Provider: -2, Known: true, Input: 500, Requested: []insight.Tool{{ID: "private-call"}}}
	j.Record(tool)
	reply := tool
	reply.Generation, reply.Requested = insight.GenStop, nil
	reply.Tools = []insight.Tool{{ID: "private-call", Result: "private-hash", Bytes: 800}}
	reply.At += 1000
	reply.ID = "private-reply"
	j.Record(reply)
	reply.At += 1000
	reply.ID = "private-later"
	j.Record(reply)
	j.Close()
	db, err = openStore()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	home, err := db.HomeActivity(0, 0, now)
	if err != nil {
		t.Fatal(err)
	}
	d := new(Desktop)
	day, err := d.DailySpend(home.AsOf, home.Snapshot)
	if err != nil || day.Totals != home.Today.Summary.Totals || day.Totals.Input+day.Totals.Output != 1710 || day.Totals.Cost != .0013 || day.Totals.Priced != 1 || day.Totals.Subscription != 3 || len(day.Sessions.Cost) != 1 {
		t.Fatal(day, err)
	}
	top := day.Sessions.Cost[0]
	if top.CostID != failure.ID {
		t.Fatal(top)
	}
	page, err := d.Activity(store.ActivityQuery{Session: top.Kind, Snapshot: day.Snapshot, From: day.Day, Until: day.AsOf + 1, Outlet: true})
	if err != nil || page.Totals != top.Totals {
		t.Fatal(page, err)
	}
	progress, err := d.SessionProgress(top.CostID, day.Snapshot)
	if err != nil || progress.Session != top.Kind || progress.Activity.Replies != 2 || progress.Activity.Tools != 1 {
		t.Fatal(progress, err)
	}
	r, err := d.SessionReview(progress.Session, progress.Snapshot)
	if err != nil || r.Handoffs.Matched != 1 || r.Carriage.Count != 1 || r.Carriage.Bytes != 800 || r.Carriage.FirstID != "private-reply" || r.Carriage.RepeatID != "private-later" || len(r.Attribution) != 2 {
		t.Fatal(r, err)
	}
	src := brief.Source{Kind: "daily", From: day.Day, Until: day.AsOf + 1, Snapshot: day.Snapshot}
	preview, err := d.AnalysisPreview(src, brief.Options{Samples: true})
	if err != nil || strings.Contains(preview.JSON+preview.Text, "private-") || strings.Contains(preview.JSON+preview.Text, "USD") || len(preview.Links) != 2 {
		t.Fatal(preview, err)
	}
}
