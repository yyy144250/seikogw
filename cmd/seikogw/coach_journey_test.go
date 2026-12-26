package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/requestshape"
	"github.com/yyy144250/seikogw/internal/store"
)

func TestDesktopCoachJourney(t *testing.T) {
	tempDB(t)
	d := new(Desktop)
	journal := func() *store.Journal {
		t.Helper()
		db, err := openStore()
		if err != nil {
			t.Fatal(err)
		}
		return db.Journal()
	}
	j := journal()
	record := func(id string, at int64, model, call string, kib int) {
		body := []byte(`{"input":[]}`)
		if kib > 0 {
			body = []byte(`{"input":[{"type":"function_call_output","call_id":"` + call +
				`","output":"` + strings.Repeat("x", kib<<10) + `"}]}`)
		}
		j.Record(insight.Event{
			ID: id, At: at, DurationMS: 1, Session: "coach", Client: "codex",
			Provider: 1, SourceKind: "api", AccountRef: "test", Model: model, Upstream: model,
			Path: "/v1/responses", Protocol: "/v1/responses", Purpose: "ordinary",
			Status: 200, Attempts: 1, Known: true, Input: 1000,
			Inbound: insight.Measure(body), Adapted: insight.Measure(body), Tools: insight.Tools(body),
		})
	}

	// The larger jump happened on the prior day. Both jumps lasted two more requests.
	now := time.Now()
	noon := time.Date(now.Year(), now.Month(), now.Day()-1, 12, 0, 0, 0, time.Local)
	prior, today := noon.AddDate(0, 0, -1).UnixMilli(), noon.UnixMilli()
	record("start", prior, "m", "", 0)
	record("resume", today, "m", "", 0)
	record("baseline", today+10, "m", "", 0)
	for i, suffix := range []string{"1", "2", "3"} {
		record("old"+suffix, prior+20+int64(i)*10, "m", "old", 96)
		record("day"+suffix, today+20+int64(i)*10, "m", "day", 32)
	}
	j.Close()
	list, err := d.Sessions(store.SessionQuery{Request: "day1"})
	if err != nil || len(list.Rows) != 1 {
		t.Fatal(list, err)
	}
	key, snap := list.Rows[0].Key, list.Snapshot
	day, err := d.DailySpend(today+100, snap)
	if err != nil {
		t.Fatal(err)
	}
	full, err := d.SessionReview(key, snap)
	if err != nil {
		t.Fatal(err)
	}
	checkAdvice := func(r store.ContextReport, prefix string, index int) {
		t.Helper()
		if len(r.Coach) < 2 || r.Coach[0].Kind != "carry" || r.Coach[0].Target != "results" ||
			r.Coach[1].Kind != "spike" || r.Coach[1].Target != "results" {
			t.Fatal(prefix, r.Coach)
		}
		s := r.Growth.Spike
		if s == nil || s.Index != index || s.State != requestshape.SpikeSustained {
			t.Fatal(prefix, s)
		}
		carrier := r.Coach[0].Carrier
		if carrier < 0 || carrier >= len(r.Repeated) {
			t.Fatal(prefix, carrier, r.Repeated)
		}
		tool := r.Repeated[carrier]
		if tool.FirstID != prefix+"1" || tool.RepeatID != prefix+"3" || tool.Repeats != 2 {
			t.Fatal(prefix, tool)
		}
		trail, err := d.SessionCarryTrail(key, snap, tool.FirstID)
		if err != nil || len(trail.Items) != 1 || trail.Items[0].NextID != prefix+"2" || trail.RepeatBytes != tool.RepeatedBytes {
			t.Fatal(prefix, trail, err)
		}
	}
	local := day.Contexts[key]
	checkAdvice(local, "day", 3)
	checkAdvice(full.Context, "old", 2)
	// Day-local #3 is #7 on the whole-session timeline.
	page, err := d.SessionGrowth(key, snap, full.Context.Growth.Spike.Index)
	if err != nil || len(page.Points) != 9 || page.Points[1].ID != "old1" || page.Points[6].ID != "day1" ||
		page.Points[6].Change == nil || page.Points[6].Change.Delta != local.Growth.Spike.Delta {
		t.Fatal(page, err)
	}

	mark, err := d.StartContextCheck(key, local.Coach[0].Target)
	if err != nil || mark.State != "waiting" || mark.Snapshot != snap {
		t.Fatal(mark, err)
	}
	j = journal()
	record("after1", mark.CutAt+10, "m", "one", 1)
	record("different", mark.CutAt+20, "other", "big", 128)
	record("after2", mark.CutAt+30, "m", "two", 2)
	record("after3", mark.CutAt+40, "m", "end", 3)
	j.Close()
	d = new(Desktop)
	watches, err := d.CostWatches()
	if err != nil || len(watches) != 1 || watches[0].Target != "results" || watches[0].Key != key {
		t.Fatal(watches, err)
	}
	v, err := d.CostCheck(watches[0].Key)
	if err != nil || v == nil || v.Target != "results" || v.State != "ready" || v.CutAt != mark.CutAt {
		t.Fatal(v, err)
	}
	b, a := v.Before, v.After
	// All result envelopes have equal size. Only the payload changes from 32 to 2 KiB on average.
	if b.Samples != 3 || a.Samples != 3 || a.ExcludedBy.Conditions != 1 ||
		!slices.Equal(b.IDs, []string{"day1", "day2", "day3"}) || !slices.Equal(a.IDs, []string{"after1", "after2", "after3"}) ||
		b.Context == nil || a.Context == nil || b.Context.Results-a.Context.Results != 3*(30<<10) ||
		b.MeanResultBytes-a.MeanResultBytes != 30<<10 || b.MeanInput != a.MeanInput {
		t.Fatal(b, a)
	}
	if err := d.ClearCostCheck(key, watches[0].CutAt); err != nil {
		t.Fatal(err)
	}
	if saved, err := d.CostCheck(key); err != nil || saved != nil {
		t.Fatal(saved, err)
	}
	if calls, err := d.SessionCalls(key, v.Latest, 0); err != nil || len(calls) != 13 {
		t.Fatal(len(calls), err)
	}
}
