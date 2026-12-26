package store

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
)

func TestContextReportWindows(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "day"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	noon := time.Date(2026, 3, 8, 12, 0, 0, 0, time.Local)
	day := Today(noon).From
	a := pairEvent("before", day-100, 1700, 0)
	a.Inbound = insight.Measure([]byte(`{"instructions":"private","input":"previous day, largest json"}`))
	a.Tools = []insight.Tool{{ID: "private-call", Name: "read", Action: "private-text", Result: "private-digest", Bytes: 4200}}
	b := a
	b.At, b.ID, b.Response = day, "first", "parent"
	b.Inbound = insight.Measure([]byte(`{"input":"today"}`))
	c := b
	c.At, c.ID, c.Session, c.Response, c.Parent = day+40, "inherited", "", "", "parent"
	c.Inbound = insight.Measure([]byte(`{"tools":[]}`))
	unknown := b
	unknown.ID, unknown.At, unknown.Response, unknown.Inbound, unknown.Tools = "missing", day+80, "", nil, nil
	invalid := unknown
	invalid.ID, invalid.At, invalid.Inbound = "invalid", day+100, &insight.Shape{Total: 5, Messages: 12}
	if err = db.write([]insight.Event{c, a, b, unknown, invalid}); err != nil {
		t.Fatal(err)
	}
	snap, err := db.ActivitySnapshot()
	if err != nil {
		t.Fatal(err)
	}
	late := a
	late.ID, late.At = "late", day+120
	if err = db.write([]insight.Event{late}); err != nil {
		t.Fatal(err)
	}
	key := insight.SessionKey(&a)
	d, err := db.DailySpend(noon, snap)
	if err != nil {
		t.Fatal(err)
	}
	today := d.Contexts[key]
	if today.Requests != 4 || today.Measured != 2 || today.Invalid != 1 || today.Peak.ID != "first" || today.Latest.ID != "inherited" || today.RepeatBytes != 4200 ||
		today.Total.Total != int64(b.Inbound.Total+c.Inbound.Total) {
		t.Fatal(today)
	}
	r, err := db.SessionReview(key, snap)
	if err != nil {
		t.Fatal(err)
	}
	full := r.Context
	if full.Requests != 5 || full.Measured != 3 || full.Peak.ID != "before" || full.Latest.ID != "inherited" || full.RepeatCount != 2 || full.RepeatBytes != 8400 || len(full.Repeated) != 1 || full.Repeated[0].Name != "read" {
		t.Fatal(full)
	}
	for _, report := range []ContextReport{today, full} {
		out, err := json.Marshal(report)
		if err != nil || strings.Contains(string(out), "private") || !strings.Contains(string(out), `"Measured":`) {
			t.Fatal(string(out), err)
		}
	}
	current, err := db.SessionReview(key, 0)
	if err != nil || current.Context.Latest.ID != "late" || current.Context.RepeatCount != 3 {
		t.Fatal(current.Context, err)
	}
}

func TestContextReportAcrossPages(t *testing.T) {
	var events []insight.Event
	for i := range 1050 {
		e := pairEvent(fmt.Sprint(i), int64(1+20*i), 200, 0)
		e.Inbound = &insight.Shape{Total: 100, Messages: 80, Other: 20}
		events = append(events, e)
	}
	events[0].Inbound = &insight.Shape{Total: 1000, Messages: 980, Other: 20}
	db, key := recheckStore(t, events...)
	r, err := db.SessionReview(key, 0)
	p := r.Context
	if err != nil || p.Measured != 1050 || p.Legacy != 1050 || p.Total.Total != 105900 || p.Peak.ID != "0" || p.Latest.ID != "1049" {
		t.Fatal(p, err)
	}
}

func TestGrowthSummaryAtDayBoundary(t *testing.T) {
	noon := time.Date(2026, 3, 8, 12, 0, 0, 0, time.Local)
	day := Today(noon).From
	a := pairEvent("before", day-100, 0, 0)
	b := pairEvent("today", day, 70, 0)
	c := pairEvent("after", day+30, 40, 0)
	a.Inbound = insight.Measure([]byte("{}"))
	b.Inbound = insight.Measure([]byte(`{"input":"long message"}`))
	c.Inbound = insight.Measure([]byte(`{"input":"x"}`))
	db, key := recheckStore(t, b, a, c)
	snap, err := db.ActivitySnapshot()
	if err != nil {
		t.Fatal(err)
	}
	d, err := db.DailySpend(noon, snap)
	if err != nil {
		t.Fatal(err)
	}
	full, err := db.SessionReview(key, d.Snapshot)
	if err != nil {
		t.Fatal(err)
	}
	today, g := d.Contexts[key].Growth, full.Context.Growth
	if today.Requests != 2 || today.Compared != 1 || today.Rise != nil || today.Fall.Index != 2 || g.Requests != 3 || g.Compared != 2 || g.Rise.Index != 2 || g.Fall.Index != 3 {
		t.Fatal(today, g)
	}
}

func TestGrowthInheritedAcrossMidnight(t *testing.T) {
	noon := time.Date(2026, 3, 8, 12, 0, 0, 0, time.Local)
	day := Today(noon).From
	a := pairEvent("anchor", day-500, 1, 0)
	a.Response = "response"
	b := pairEvent("long", day-100, 1, 0)
	b.Session, b.Parent, b.DurationMS = "", "response", 200
	c := pairEvent("today", day+10, 1, 0)
	d := pairEvent("next", day+30, 1, 0)
	d.Inbound.Total, d.Inbound.Messages = 2100, 100
	db, key := recheckStore(t, a, c, d, b)
	for _, snap := range []int64{4, 3} {
		report, err := db.DailySpend(noon, snap)
		if err != nil {
			t.Fatal(err)
		}
		g := report.Contexts[key].Growth
		if g.Requests != 2 || g.Compared != 4-int(snap) || (g.Rise != nil) != (snap == 3) {
			t.Fatal(snap, g)
		}
	}
}
