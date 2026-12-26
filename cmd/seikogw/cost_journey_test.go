package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/store"
)

// Exercise the same reads and writes as the desktop. A watch uses the live
// journal, even when the user starts it from an earlier daily report.
func TestDesktopCostJourney(t *testing.T) {
	t.Setenv("SEIKOGW_DB_PATH", filepath.Join(t.TempDir(), "history.db"))
	record := func(id string, at, input int64) {
		t.Helper()
		db, err := openStore()
		if err != nil {
			t.Fatal(err)
		}
		j := db.Journal()
		body := []byte(`{"input":"` + strings.Repeat("q", int(input)) + `"}`)
		j.Record(insight.Event{
			ID: id, At: at, DurationMS: 50, Session: "session", Client: "codex",
			Provider: 1, SourceKind: "api", AccountRef: "test", Model: "alias", Upstream: "upstream",
			Path: "/v1/responses", Protocol: "/v1/responses", Purpose: "ordinary",
			Status: 200, Attempts: 1, Known: true, Input: input,
			Inbound: insight.Measure(body), Adapted: insight.Measure(body),
		})
		j.Close()
	}
	d := new(Desktop)
	// The two calls in the historic report always share one local day.
	now := time.Now()
	noon := time.Date(now.Year(), now.Month(), now.Day()-1, 12, 0, 0, 0, time.Local).UnixMilli()
	record("first", noon, 1100)
	record("second", noon+1000, 3300)
	list, err := d.Sessions(store.SessionQuery{Request: "second"})
	if err != nil || len(list.Rows) != 1 {
		t.Fatal(list, err)
	}
	key := list.Rows[0].Key
	day, err := d.DailySpend(noon+2000, list.Snapshot)
	if err != nil || len(day.Opportunities) != 1 || day.Opportunities[0].Session != key || day.Opportunities[0].Opportunity.Kind != "input_growth" {
		t.Fatal(day.Opportunities, err)
	}
	record("between", noon+3000, 1900)
	mark, err := d.StartCostCheck(key)
	if err != nil || mark.State != "waiting" || mark.Snapshot <= day.Snapshot || mark.Before.Samples != 3 {
		t.Fatal(mark, err)
	}
	record("after", mark.CutAt+1, 1000)
	d = new(Desktop)
	watches, err := d.CostWatches()
	if err != nil || len(watches) != 1 || watches[0].Key != key {
		t.Fatal(watches, err)
	}
	check, err := d.CostCheck(watches[0].Key)
	if err != nil || check == nil || check.State != "ready" || check.Before.MeanInput != 2100 || check.After.MeanInput != 1000 {
		t.Fatal(check, err)
	}
	// The JSON string size includes both quotes. Each view must use its own snapshot.
	today := day.Contexts[key]
	full, err := d.SessionReview(key, check.Latest)
	if err != nil || today.Measured != 2 || today.Total.Messages != 4404 ||
		full.Context.Measured != 4 || full.Context.Total.Messages != 7308 ||
		full.Context.Peak == nil || full.Context.Peak.ID != "second" ||
		full.Context.Latest == nil || full.Context.Latest.ID != "after" ||
		check.Before.Context == nil || check.Before.Context.Messages != 6306 ||
		check.After.Context == nil || check.After.Context.Messages != 1002 {
		t.Fatal(err, today, full.Context, check)
	}
	if err := d.ClearCostCheck(key, watches[0].CutAt); err != nil {
		t.Fatal(err)
	}
	if saved, err := d.CostWatches(); err != nil || len(saved) != 0 {
		t.Fatal(saved, err)
	}
	target, err := d.StartContextCheck(key, "messages")
	if err != nil || target.State != "waiting" || target.Target != "messages" {
		t.Fatal(target, err)
	}
	if _, err := d.StartCostCheck(key); err == nil {
		t.Fatal("replaced context check")
	}
	if saved, err := d.CostWatches(); err != nil || len(saved) != 1 || saved[0].Target != target.Target {
		t.Fatal(saved, err)
	}
	if saved, err := d.CostCheck(key); err != nil || saved == nil || saved.CutAt != target.CutAt || saved.Target != target.Target {
		t.Fatal(saved, err)
	}
	if err := d.ClearCostCheck(key, target.CutAt); err != nil {
		t.Fatal(err)
	}
	for snapshot, count := range map[int64]int{day.Snapshot: 2, check.Latest: 4} {
		rows, err := d.SessionCalls(key, snapshot, 0)
		if err != nil || len(rows) != count {
			t.Fatal(snapshot, rows, err)
		}
	}
}
