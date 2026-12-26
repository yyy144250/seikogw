package store

import (
	"fmt"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/trace"
)

func pairEvent(id string, at, input, read int64) insight.Event {
	return insight.Event{ID: id, At: at, DurationMS: 10, Session: "pair", Client: "codex",
		AccountRef: "account", Provider: 1, SourceKind: "api", Model: "entry", Upstream: "upstream",
		Purpose: "ordinary", Path: "/responses", Protocol: "/responses", Status: 200, Attempts: 1,
		Known: true, Input: input, Cached: read, CacheReported: true,
		Inbound: &insight.Shape{Total: 2000, Other: 2000}, Adapted: &insight.Shape{Total: 2000, Other: 2000}}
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
		"invalid-context":  func(e *insight.Event) { e.Inbound.Messages = 10 },
		"invalid-adapted":  func(e *insight.Event) { e.Adapted.Tools = -10 },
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

func TestSessionFindingsObservedConditions(t *testing.T) {
	wired := func(id string, at, input int64) insight.Event {
		e := pairEvent(id, at, input, 0)
		e.StreamRequested, e.StreamEnd = new(bool), insight.NonStream
		e.Wire = &trace.Trace{Inbound: "medium", OutputLimit: "unset",
			Attempts: []trace.Attempt{{Protocol: e.Protocol, Effort: "medium", Status: 200}}}
		return e
	}
	a := wired("a", 1, 1000)
	a.Cached = 900
	for name, change := range map[string]func(*insight.Event){
		"client":         func(e *insight.Event) { e.Client = "another" },
		"device":         func(e *insight.Event) { e.OriginDevice = "remote" },
		"builtin":        func(e *insight.Event) { e.CodexBuiltin = true },
		"task":           func(e *insight.Event) { e.Task.ID = "task" },
		"purpose source": func(e *insight.Event) { e.PurposeSource = "metadata" },
		"launcher":       func(e *insight.Event) { e.LauncherRevision = "rev" },
		"expected":       func(e *insight.Event) { e.ExpectedModel = "model" },
		"window":         func(e *insight.Event) { e.ConfiguredWindow = 120000 },
		"classification": func(e *insight.Event) { e.Inbound.Version = 1 },
		"stream absent":  func(e *insight.Event) { e.StreamRequested = nil },
		"stream":         func(e *insight.Event) { *e.StreamRequested, e.StreamEnd = true, insight.Completed },
		"trace absent":   func(e *insight.Event) { e.Wire = nil },
		"limit":          func(e *insight.Event) { e.Wire.OutputLimit = "4000" },
		"inbound":        func(e *insight.Event) { e.Wire.Inbound = "low" },
		"outbound":       func(e *insight.Event) { e.Wire.Attempts[0].Effort = "high" },
	} {
		t.Run(name, func(t *testing.T) {
			for _, input := range []int64{1000, 3000} {
				b := wired("b", 20, input)
				change(&b)
				var o sessionObservations
				o.add(&a)
				o.add(&b)
				if got := o.report(); len(got) != 0 || o.growth.Samples != 0 || o.drop.Samples != 0 {
					t.Fatal(got, o)
				}
			}
		})
	}
	// Task counters advance with every request. They do not change identity.
	b := wired("b", 20, 1000)
	a.Task.ID, b.Task.ID, b.Task.Used = "task", "task", 1
	var o sessionObservations
	o.add(&a)
	o.add(&b)
	if got := o.report(); len(got) != 1 || got[0].Kind != "cache_drop" {
		t.Fatal(got)
	}
}

func TestSessionPairEvidence(t *testing.T) {
	for name, change := range map[string]func(*insight.Event){
		"no ID":         func(e *insight.Event) { e.ID = "" },
		"no client":     func(e *insight.Event) { e.Client = "" },
		"no source":     func(e *insight.Event) { e.SourceKind = "" },
		"relay":         func(e *insight.Event) { e.RelayOnly = true },
		"local":         func(e *insight.Event) { e.Path = "local" },
		"unmetered":     func(e *insight.Event) { e.Known = false },
		"cache":         func(e *insight.Event) { e.Cached = e.Input + 1 },
		"text gap":      func(e *insight.Event) { e.Audit = &insight.Audit{TextGap: &insight.Discrepancy{}} },
		"model changed": func(e *insight.Event) { e.Audit = &insight.Audit{Changed: true} },
		"model differs": func(e *insight.Event) { e.Audit = &insight.Audit{Different: true} },
		"truncated":     func(e *insight.Event) { e.Wire.Truncated = true },
		"no attempt":    func(e *insight.Event) { e.Wire.Attempts = nil },
		"count":         func(e *insight.Event) { e.Wire.Attempts = append(e.Wire.Attempts, e.Wire.Attempts[0]) },
		"protocol":      func(e *insight.Event) { e.Wire.Attempts[0].Protocol = "chat" },
		"status":        func(e *insight.Event) { e.Wire.Attempts[0].Status = 502 },
		"fallback":      func(e *insight.Event) { e.Wire.Attempts[0].Fallback = true },
		"forwarded":     func(e *insight.Event) { e.Wire.Attempts[0].Relay = true },
		"inbound":       func(e *insight.Event) { e.Wire.Inbound = "other" },
		"outbound":      func(e *insight.Event) { e.Wire.Attempts[0].Effort = "unknown" },
		"limit":         func(e *insight.Event) { e.Wire.OutputLimit = "unknown" },
	} {
		t.Run(name, func(t *testing.T) {
			e := pairEvent("a", 1, 1000, 800)
			e.Wire = &trace.Trace{Inbound: "unset", OutputLimit: "unset",
				Attempts: []trace.Attempt{{Protocol: e.Protocol, Effort: "unset", Status: 200}}}
			change(&e)
			if pairEvidence(&e) {
				t.Fatal("unexpected comparable evidence")
			}
		})
	}
}

func TestSessionFindingsOverlapAndAdjacency(t *testing.T) {
	events := []insight.Event{
		pairEvent("a", 1, 1000, 800), pairEvent("b", 20, 3000, 0),
		pairEvent("c", 30, 1000, 0), pairEvent("d", 45, 3000, 0),
		pairEvent("e", 70, 1000, 0), pairEvent("f", 85, 3000, 0),
		pairEvent("g", 100, 1000, 0), pairEvent("h", 115, 3000, 0),
	}
	// c starts in b's last observed millisecond and also overlaps d.
	events[2].DurationMS = 20
	events[5].Known = false
	var o sessionObservations
	for i := range events {
		o.add(&events[i])
	}
	got := o.report()
	if len(got) != 1 || got[0].PreviousID != "g" || got[0].ID != "h" || got[0].Samples != 1 {
		t.Fatal(got)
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
	first.Inbound = &insight.Shape{Total: 100, Instructions: 60, Other: 40}
	second.Inbound = &insight.Shape{Total: 10100, Instructions: 60, Results: 10000, Other: 40}
	third.Inbound = &insight.Shape{Total: 10050, Instructions: 10, Results: 10000, Other: 40}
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
