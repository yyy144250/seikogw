package store

import (
	"github.com/yyy144250/seikogw/internal/insight"
	"testing"
)

func TestProjectDriversSnapshot(t *testing.T) {
	db, now, bind := healthFixture(t)
	key := bind("demo")
	r, err := db.ProjectHealth(now, 7)
	if err != nil {
		t.Fatal(err)
	}
	event := func(id string, at, n int64) insight.Event {
		e := sampleStream(id, at)
		e.LauncherRevision, e.Known, e.Input, e.Purpose = key, true, n, "ordinary"
		return e
	}
	p := r.Period
	old := event("old", p.Previous, 30)
	old.Upstream = "other"
	current := event("now", p.From, 100)
	next := event("next", p.Until-1, 20)
	next.Purpose = "compact"
	next.StreamEnd = insight.MissingEnd
	if err = db.write([]insight.Event{old, current, next}); err != nil {
		t.Fatal(err)
	}
	r, err = db.ProjectHealth(now, 7)
	if err != nil {
		t.Fatal(err)
	}
	q := ProjectSelection{r.Rows[0].Key, r.Period, r.Snapshot}
	late := event("late", p.From+1, 0)
	late.Known = false
	if err = db.write([]insight.Event{late}); err != nil {
		t.Fatal(err)
	}
	d, err := db.ProjectDrivers(q)
	if err != nil || len(d.Series) != 7 || d.Series[0].Input != 100 || d.Series[6].Input != 20 || d.Summary.After.Completed != 1 ||
		len(d.Targets) != 2 || *d.Targets[0].Contribution != 120 || *d.Targets[1].Contribution != -30 || *d.Purposes[0].Contribution != 70 {
		t.Fatal(d, err)
	}
	for _, g := range d.Purposes {
		page, err := db.Activity(ActivityQuery{Purpose: g.Key, Outlet: true, From: p.From, Until: p.Until, ProjectID: q.Key, Snapshot: q.Snapshot})
		if err != nil || page.Count != 1 || page.Totals != g.After.Totals {
			t.Fatal(page, err)
		}
	}
	q.Snapshot++
	d, err = db.ProjectDrivers(q)
	if err != nil || d.Summary.Tokens != nil || d.Targets[0].Contribution != nil || d.Summary.After.Known != 2 {
		t.Fatal(d, err)
	}
	q.Period.Previous--
	if _, err = db.ProjectDrivers(q); err == nil {
		t.Fatal("forged period")
	}
}
