package main

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/store"
)

func TestDesktopWeeklyJourney(t *testing.T) {
	tempDB(t)
	d := new(Desktop)
	first, err := d.ProjectWeekly(0)
	if err != nil || first.Active != 0 || first.Signals == nil {
		t.Fatal(first, err)
	}
	db, err := openStore()
	if err != nil {
		t.Fatal(err)
	}
	id := uuid.NewString()
	label, err := db.ProjectIdentity("fixture", id)
	if err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err = db.LinkProject(id, label, ""); err != nil {
		db.Close()
		t.Fatal(err)
	}
	j := db.Journal()
	for _, start := range []int64{first.Period.Previous, first.Period.From} {
		for i := 0; i < 3; i++ {
			e := insight.Event{At: start + time.Hour.Milliseconds() + int64(i), ID: uuid.NewString(), Status: 200, Path: "/v1/responses", Model: "test", Task: insight.Task{ID: id}, Known: true, Input: 2000, Attempts: 1}
			if start == first.Period.From {
				e.Input = 4000
				if i < 2 {
					e.Status = 502
				}
			}
			j.Record(e)
		}
	}
	j.Close()
	r, err := d.ProjectWeekly(0)
	if err != nil || r.Active != 1 || r.Comparable != 1 || len(r.Signals) != 2 || r.Signals[0].Kind != "failures" || r.Signals[1].Kind != "mean_up" {
		t.Fatal(r, err)
	}
	preview, err := d.ProjectWeeklyPreview()
	if err != nil || preview.Active != 1 || preview.Count != 2 || preview.Until != r.Period.Until || preview.Label != "fixture" || preview.Fact != r.Signals[0].Fact {
		t.Fatal(preview, err)
	}
	r.Rows = append(r.Rows, store.ProjectHealthRow{Key: "duplicate", Label: "fixture / duplicate"})
	if weeklyPreview(r).Label != r.Rows[0].Label {
		t.Fatal("ambiguous project name in preview")
	}
	key := r.Signals[0].Key
	page, err := d.Activity(store.ActivityQuery{ProjectID: key, Snapshot: r.Snapshot, From: r.Period.From, Until: r.Period.Until, Outcome: "failure", Outlet: true})
	if err != nil || page.Count != 2 {
		t.Fatal(page, err)
	}
	drivers, err := d.ProjectDrivers(store.ProjectSelection{Key: key, Snapshot: r.Snapshot, Period: r.Period})
	if err != nil || drivers.Summary.Tokens == nil || drivers.Summary.Tokens.Delta != 6000 {
		t.Fatal(drivers, err)
	}
	if _, err = d.ProjectWeekly(8); err == nil {
		t.Fatal("unsupported week")
	}
}
