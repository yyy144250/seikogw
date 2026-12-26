package store

import (
	"github.com/google/uuid"
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
	"testing"
	"time"
)

func TestProjectWeeklyJournal(t *testing.T) {
	db, now, bind := healthFixture(t)
	a, b, c := bind("one"), bind("two"), bind("three")
	empty, err := db.ProjectWeekly(now, 0)
	if err != nil || empty.Active != 0 || len(empty.Rows) != 0 || empty.Period.Until != time.Date(2026, 5, 11, 0, 0, 0, 0, time.Local).UnixMilli() {
		t.Fatal(empty, err)
	}
	p := empty.Period
	event := func(owner string, at, input int64) insight.Event {
		e := sampleStream(uuid.NewString(), at)
		e.LauncherRevision, e.Input, e.Output, e.Known = owner, input, 0, true
		return e
	}
	partial := event(b, p.From, 0)
	partial.Known = false
	skip := event(a, p.From, 777)
	skip.RelayOnly = true
	if err = db.write([]insight.Event{
		event(a, p.Previous, 100), event(a, p.From, 200), event(a, p.Until-1, 500),
		event(b, p.From-1, 5), partial, event(c, p.Previous, 0), event("", p.From, 2000),
		skip, event(a, p.Until, 5000), event(a, p.Previous-1, 1000),
	}); err != nil {
		t.Fatal(err)
	}
	r, err := db.ProjectWeekly(now, 0)
	if err != nil || r.Active != 2 || r.Comparable != 1 || len(r.Rows) != 3 || r.Assigned.Tokens != nil ||
		r.Unassigned.After.Input != 2000 || r.Assigned.After.Input != 700 || r.Assigned.Before.Input != 105 {
		t.Fatal(err, r)
	}
	if r.Days[0].Before.Input != 100 || r.Days[0].After.Requests != 2 || r.Days[0].After.Known != 1 ||
		r.Days[6].After.Input != 500 || r.Days[6].Before.Input != 5 || r.Days[3].After.Requests != 0 {
		t.Fatal(r.Days)
	}
	if err = db.write([]insight.Event{event(a, p.From, 300)}); err != nil {
		t.Fatal(err)
	}
	drill, err := db.ProjectDrivers(ProjectSelection{Key: r.Rows[0].Key, Snapshot: r.Snapshot, Period: r.Period})
	if err != nil || drill.Summary.After.Input != 700 {
		t.Fatal(drill.Summary, err)
	}
	past, err := db.ProjectWeekly(now, 1)
	if err != nil || past.Assigned.After.Input != 105 || past.Assigned.Before.Input != 1000 || past.Offset != 1 {
		t.Fatal(past, err)
	}
	rolling, err := db.ProjectWeekly(now, metering.RollingWeek)
	if err != nil || rolling.Period.Until <= p.Until || rolling.Assigned.After.Input != 5500 {
		t.Fatal(rolling.Assigned, err)
	}
	if _, err = db.ProjectWeekly(now, 8); err == nil {
		t.Fatal("invalid offset")
	}
}
