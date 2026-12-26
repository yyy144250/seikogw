package main

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/store"
)

func TestDesktopGrowthJourney(t *testing.T) {
	t.Setenv("SEIKOGW_DB_PATH", filepath.Join(t.TempDir(), "growth.db"))
	d := new(Desktop)
	now := time.Now()
	noon := time.Date(now.Year(), now.Month(), now.Day()-1, 12, 0, 0, 0, time.Local).UnixMilli()
	record := func(id string, at int64, withTool bool) {
		t.Helper()
		db, err := openStore()
		if err != nil {
			t.Fatal(err)
		}
		j := db.Journal()
		e := insight.Event{ID: id, At: at, DurationMS: 1, Session: "one", Client: "codex", Model: "model", Attempts: 1, Status: 200, Known: true, Input: 100, Inbound: insight.Measure([]byte("{}"))}
		if withTool {
			e.Inbound = insight.Measure([]byte(`{"input":[{"type":"function_call_output","output":"example"}]}`))
			e.Tools = []insight.Tool{{ID: "one", Result: "digest", Bytes: 9}}
		}
		j.Record(e)
		j.Close()
	}
	record("yesterday", noon-24*3600_000, false)
	record("first", noon, true)
	record("second", noon+10, true)
	list, err := d.Sessions(store.SessionQuery{Request: "second"})
	if err != nil || len(list.Rows) != 1 {
		t.Fatal(list, err)
	}
	key, snap := list.Rows[0].Key, list.Snapshot
	record("later", noon+100, true)
	d = new(Desktop)
	day, err := d.DailySpend(noon+1000, snap)
	if err != nil || day.Contexts[key].Growth.Requests != 2 || day.Contexts[key].Growth.Rise != nil {
		t.Fatal(day.Contexts[key], err)
	}
	r, err := d.SessionReview(key, snap)
	if err != nil || r.Context.Growth.Rise == nil || r.Context.Growth.Rise.Index != 2 {
		t.Fatal(r.Context, err)
	}
	page, err := d.SessionGrowth(key, snap, 2)
	if err != nil || page.Total != 3 || page.Points[1].ID != "first" || *page.Points[1].Change != *r.Context.Growth.Rise {
		t.Fatal(page, err)
	}
	for _, s := range []int64{snap, snap + 1} {
		trail, err := d.SessionCarryTrail(key, s, page.Points[1].ID)
		if err != nil || trail.RepeatBytes != 9*(s-2) || trail.Items[0].NextID != "second" {
			t.Fatal(trail, err)
		}
	}
	if _, err := d.SessionGrowth(key, snap, 4); err == nil {
		t.Fatal("stale read")
	}
	if _, err := d.SessionCarryTrail(key, snap, "later"); err == nil {
		t.Fatal("outside snapshot")
	}
}
