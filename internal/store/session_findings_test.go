package store

import (
	"fmt"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/yyy144250/seikogw/internal/insight"
)

func pairEvent(id string, at, input, read int64) insight.Event {
	return insight.Event{ID: id, At: at, DurationMS: 10, Session: "pair", Client: "codex",
		AccountRef: "account", Provider: 1, SourceKind: "api", Model: "entry", Upstream: "upstream",
		Purpose: "ordinary", Path: "/responses", Protocol: "/responses", Status: 200, Attempts: 1,
		Known: true, Input: input, Cached: read, CacheReported: true,
		Inbound: &insight.Shape{Total: 2000}, Adapted: &insight.Shape{Total: 2000}}
}

func TestSessionFindingsAcrossTimeline(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	events := []insight.Event{
		pairEvent("first", 1, 1000, 800),
		pairEvent("growth", 20, 3000, 2500),
		pairEvent("drop", 40, 3000, 300),
		pairEvent("failed", 60, 1000, 0),
		pairEvent("no-meter", 80, 0, 0),
	}
	events[3].Status = 502
	events[4].Status = 401
	events[4].Known = false
	for i := range 32 {
		e := pairEvent(fmt.Sprint("title", i), 100+int64(i)*20, 1, 0)
		e.Purpose = "title"
		e.Inbound = nil
		events = append(events, e)
	}
	if err = db.write(events); err != nil {
		t.Fatal(err)
	}
	list, err := db.Sessions(SessionQuery{Request: "growth"})
	if err != nil || list.Total != 1 {
		t.Fatal(err, list)
	}
	key, snap := list.Rows[0].Key, list.Snapshot
	if err = db.write([]insight.Event{pairEvent("intervening", 15, 1000, 0)}); err != nil {
		t.Fatal(err)
	}
	r, err := db.SessionReview(key, snap)
	if err != nil || len(r.Findings) != 3 || r.ComparablePairs != 2 {
		t.Fatal(err, r.Findings, r.ComparablePairs)
	}
	want := []SessionFinding{
		{Kind: "failed_usage", ID: "failed", Hits: 1, Samples: 2, After: 1000},
		{Kind: "input_growth", ID: "growth", PreviousID: "first", Hits: 1, Samples: 2, Before: 1000, After: 3000},
		{Kind: "cache_drop", ID: "drop", PreviousID: "growth", Hits: 1, Samples: 1, Before: 2500, After: 300, BeforeRate: 2500.0 / 3000, AfterRate: 0.1},
	}
	if !reflect.DeepEqual(r.Findings, want) {
		t.Fatal(r.Findings)
	}
	for _, f := range r.Findings {
		p, err := db.Activity(ActivityQuery{ID: f.ID, Session: key, Snapshot: snap, Limit: 1})
		if err != nil || p.Count != 1 || p.Rows[0].ID != f.ID || p.Rows[0].Session != key || p.Snapshot != snap {
			t.Fatal(err, p)
		}
	}
	newer, err := db.SessionReview(key, 0)
	if err != nil || len(newer.Findings) != 2 || newer.Findings[1].Kind != "auxiliary" || newer.Findings[1].Hits != 32 || newer.Findings[1].Samples != 38 {
		t.Fatal(err, newer.Findings)
	}
}

func TestSessionFindingsRequireComparablePairs(t *testing.T) {
	for name, change := range map[string]func(e *insight.Event){
		"overlap":          func(e *insight.Event) { e.At = 9 },
		"unknown-duration": func(e *insight.Event) { e.DurationMS = 0 },
		"model":            func(e *insight.Event) { e.Model = "different" },
		"upstream":         func(e *insight.Event) { e.Upstream = "different" },
		"missing-target":   func(e *insight.Event) { e.Upstream = "" },
		"purpose":          func(e *insight.Event) { e.Purpose = "review" },
		"unknown-purpose":  func(e *insight.Event) { e.Purpose = "" },
		"missing-account":  func(e *insight.Event) { e.AccountRef = "" },
		"another-account":  func(e *insight.Event) { e.AccountRef = "another" },
		"missing-context":  func(e *insight.Event) { e.Inbound = nil },
		"missing-adapted":  func(e *insight.Event) { e.Adapted = nil },
		"missing-end":      func(e *insight.Event) { e.StreamEnd = insight.MissingEnd },
		"conflict":         func(e *insight.Event) { e.Audit = &insight.Audit{Invalid: true} },
		"fallback":         func(e *insight.Event) { e.Attempts = 2 },
	} {
		t.Run(name, func(t *testing.T) {
			var o sessionObservations
			first := pairEvent("a", 1, 1000, 800)
			next := pairEvent("b", 20, 3000, 0)
			change(&next)
			o.add(&first)
			o.add(&next)
			if len(o.report()) != 0 || o.growth.Samples != 0 {
				t.Fatal(o)
			}
		})
	}
	for _, e := range []insight.Event{pairEvent("tiny", 20, 80, 0), pairEvent("much larger", 20, 1400, 0), pairEvent("missing", 20, 1000, 0)} {
		if e.ID == "missing" {
			e.CacheReported = false
		}
		first := pairEvent("first", 1, 1000, 800)
		var o sessionObservations
		o.add(&first)
		o.add(&e)
		if len(o.report()) != 0 || o.drop.Samples != 0 {
			t.Fatal(o)
		}
	}
}

func TestSessionIndexedListPagination(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var events []insight.Event
	for i := range 65 {
		events = append(events, insight.Event{ID: fmt.Sprint(i), Session: fmt.Sprint(i), Client: "codex", At: int64(i/2) + 1, Response: fmt.Sprint("response", i)})
	}
	events = append(events,
		insight.Event{ID: "child", Parent: "response0", Response: "nested", Client: "codex", At: 200},
		insight.Event{ID: "grandchild", Parent: "nested", Client: "codex", At: 300},
		insight.Event{ID: "another", Parent: "response0", Client: "codex", At: 201},
		insight.Event{ID: "other-client", Parent: "response0", Client: "other", At: 400},
		insight.Event{ID: "unlinked", Parent: "missing", Client: "codex", At: 500},
	)
	if err = db.write(events); err != nil {
		t.Fatal(err)
	}
	check := func(snap, latest int64) int64 {
		t.Helper()
		for _, skip := range []int{0, 30, 60, 90} {
			fast, err := db.Sessions(SessionQuery{Snapshot: snap, Offset: skip})
			if err != nil {
				t.Fatal(err)
			}
			snap = fast.Snapshot
			all, err := db.Sessions(SessionQuery{Snapshot: snap, Offset: skip, Client: "codex"})
			if err != nil || !reflect.DeepEqual(fast, all) {
				t.Fatal(skip, err, fast, all)
			}
			if skip == 0 && (fast.Total != 65 || fast.Rows[0].Latest != latest) {
				t.Fatal(fast)
			}
		}
		return snap
	}
	snap := check(0, 300)
	if err = db.write([]insight.Event{{ID: "duplicate", Response: "response0", Client: "codex", At: 100}}); err != nil {
		t.Fatal(err)
	}
	check(0, 33)
	check(snap, 300)
	got, err := db.Sessions(SessionQuery{Request: "grandchild", Snapshot: snap})
	if err != nil || got.Total != 1 || got.Rows[0].Count != 4 {
		t.Fatal(err, got)
	}
	got, err = db.Sessions(SessionQuery{Request: "grandchild"})
	if err != nil || got.Total != 0 {
		t.Fatal(err, got)
	}
}

func TestFindingContextChange(t *testing.T) {
	first := pairEvent("first", 1, 1000, 900)
	second := pairEvent("second", 20, 4000, 3000)
	third := pairEvent("third", 40, 4000, 100)
	first.Inbound = &insight.Shape{Total: 100, Instructions: 60}
	second.Inbound = &insight.Shape{Total: 10100, Instructions: 60, Results: 10000}
	third.Inbound = &insight.Shape{Total: 10050, Instructions: 10, Results: 10000}
	var o sessionObservations
	for _, e := range []insight.Event{first, second, third} {
		o.add(&e)
	}
	findings := o.report()
	if len(findings) != 2 || findings[0].Part != "results" || findings[0].DeltaBytes != 10000 || findings[1].Part != "instructions" || findings[1].DeltaBytes != -50 {
		t.Fatal(findings)
	}
	// No stale hint when a stronger example has tied or unclassified changes.
	for _, next := range []insight.Shape{{Tools: 30, Messages: 30}, {Other: 100, Messages: 20}, {}} {
		f := findings[0]
		f.contextChange(&insight.Shape{}, &next, false)
		if f.Part != "" || f.DeltaBytes != 0 {
			t.Fatal(f)
		}
	}
}
