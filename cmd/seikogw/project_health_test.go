package main

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/store"
)

func TestDesktopProjectHealthJourney(t *testing.T) {
	tempDB(t)
	d := new(Desktop)
	open := func() *store.Store {
		t.Helper()
		db, err := openStore()
		if err != nil {
			t.Fatal(err)
		}
		return db
	}
	db := open()
	defer db.Close()
	task, other := uuid.NewString(), uuid.NewString()
	for _, id := range []string{task, other} {
		label, err := db.ProjectIdentity("same", id)
		if err != nil {
			t.Fatal(err)
		}
		if err = db.LinkProject(id, label, ""); err != nil {
			t.Fatal(err)
		}
	}
	// Keep both periods well away from a midnight rollover during the test.
	now := time.Now()
	noon := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, time.Local)
	prior, current := noon.AddDate(0, 0, -10).UnixMilli(), noon.AddDate(0, 0, -3).UnixMilli()
	j := open().Journal()
	record := func(id, taskID, session string, at, input int64, kib int) {
		body := []byte(`{"instructions":"` + strings.Repeat("x", kib<<10) + `"}`)
		j.Record(insight.Event{
			ID: id, At: at, DurationMS: 1, Task: insight.Task{ID: taskID}, Session: session,
			Client: "codex", Provider: 1, SourceKind: "api", AccountRef: "test",
			Model: "alias", Upstream: "actual", Path: "/v1/responses", Protocol: "/v1/responses",
			Purpose: "ordinary", Status: 200, Attempts: 1, Known: true, Input: input,
			Inbound: insight.Measure(body), Adapted: insight.Measure(body),
		})
	}
	record("prior", task, "work", prior, 100, 10)
	for i := range 3 {
		record("baseline"+strconv.Itoa(i), task, "work", current+int64(i)*10, 150, 10)
	}
	record("other", other, "work", current, 900, 10)
	record("unassigned", "", "work", current, 800, 10)
	j.Close()

	health, err := d.ProjectHealth(7)
	if err != nil || len(health.Rows) != 2 || health.Assigned.After.Requests != 4 || health.Unassigned.After.Requests != 1 {
		t.Fatal(health, err)
	}
	row := health.Rows[0]
	if row.Before.Requests != 1 || row.After.Requests != 3 || row.Tokens == nil ||
		row.Tokens.Delta != 350 || row.Tokens.Volume != 200 || row.Tokens.PerRequest != 150 || row.CostDelta != nil {
		t.Fatal(row)
	}
	q := store.ProjectSelection{Key: row.Key, Period: health.Period, Snapshot: health.Snapshot}
	// A late write in the selected period only appears after refreshing the chart.
	j = open().Journal()
	record("late", task, "", current+50, 400, 1)
	j.Close()
	drivers, err := d.ProjectDrivers(q)
	if err != nil || len(drivers.Series) != 7 || drivers.Summary.After.Requests != 3 ||
		len(drivers.Targets) != 1 || drivers.Targets[0].Key != "actual" ||
		drivers.Targets[0].Contribution == nil || *drivers.Targets[0].Contribution != 350 || len(drivers.Purposes) != 1 {
		t.Fatal(drivers, err)
	}
	filter := store.ActivityQuery{
		ProjectID: q.Key, From: q.Period.From, Until: q.Period.Until, Snapshot: q.Snapshot,
		Target: drivers.Targets[0].Key, Purpose: drivers.Purposes[0].Key,
	}
	page, err := d.Activity(filter)
	if err != nil || page.Count != 3 || page.Totals.Input != 450 {
		t.Fatal(page, err)
	}
	context, err := d.ProjectContext(q)
	if err != nil || context.Sessions != 1 || context.PartialSessions != 1 ||
		context.MissingSession != 0 || context.Requests != 3 || context.Recurring != 1 || len(context.Examples) != 1 {
		t.Fatal(context, err)
	}
	ex := context.Examples[0]
	if ex.RequestID != "baseline2" || ex.Target != "instructions" || !ex.Partial {
		t.Fatal(ex)
	}
	filter.ID = ex.RequestID
	evidence, err := d.Activity(filter)
	if err != nil || len(evidence.Rows) != 1 || evidence.Rows[0].Task.ID != task || evidence.Rows[0].Session == "" {
		t.Fatal(evidence, err)
	}
	fresh, err := d.ProjectHealth(7)
	if err != nil || fresh.Snapshot <= q.Snapshot || len(fresh.Rows) != 2 || fresh.Rows[0].After.Requests != 4 {
		t.Fatal(fresh, err)
	}
	q.Period, q.Snapshot = fresh.Period, fresh.Snapshot
	if v, err := d.ProjectContext(q); err != nil || v.MissingSession != 1 || v.Requests != 3 {
		t.Fatal(v, err)
	}

	key := evidence.Rows[0].Session
	mark, err := d.StartContextCheck(key, ex.Target)
	if err != nil || mark.State != "waiting" || mark.Snapshot != fresh.Snapshot {
		t.Fatal(mark, err)
	}
	// Follow-up reads live data independently of the completed chart days.
	j = open().Journal()
	for i := range 3 {
		at := mark.CutAt + 10 + int64(i)*10
		record("initial"+strconv.Itoa(i), task, "work", at, 150, 2)
		record("later"+strconv.Itoa(i), task, "work", at+(48*time.Hour).Milliseconds(), 150, 3)
	}
	j.Close()
	d = new(Desktop)
	checks, err := d.ProjectFollowups(q.Key)
	if err != nil || len(checks.Rows) != 1 || checks.Rows[0].Key != key ||
		checks.Rows[0].State != "sustained" || checks.Rows[0].Before.MeanBytes-checks.Rows[0].Recent.MeanBytes != 7<<10 {
		t.Fatal(checks, err)
	}
}
