package store

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/yyy144250/seikogw/internal/insight"
)

func TestSessionCarryTrail(t *testing.T) {
	old := insight.Tool{ID: "private-id", Result: "private-old", Name: "list", Bytes: 300}
	a := insight.Tool{ID: old.ID, Result: "private-new", Action: "private-args", Bytes: 120}
	b := insight.Tool{ID: "private-b", Result: a.Result, Name: "edit", Bytes: 200}
	once := insight.Tool{ID: "private-once", Result: "private-o", Name: "/private/path", Bytes: 500}
	before := pairEvent("before", 10, 0, 0)
	before.Tools = []insight.Tool{old}
	start := pairEvent("start", 20, 0, 0)
	start.Response, start.DurationMS = "response", 1000
	start.Tools = []insight.Tool{a, old, b, a, once, old}
	a.Name = "read"
	child := pairEvent("child", 20, 0, 0)
	child.Parent, child.Session = start.Response, ""
	child.Tools = []insight.Tool{old, a, b, a}
	last := pairEvent("last", 30, 0, 0)
	last.Tools = []insight.Tool{a}
	other := pairEvent("other", 25, 0, 0)
	other.Session, other.Tools = "elsewhere", []insight.Tool{a, once}

	// Write out of order. The child ties with start and is disambiguated
	// by rowid. A later duplicate response invalidates only newer snapshots.
	db, key := recheckStore(t, last, start, child, before, other)
	duplicate := pairEvent("late", 15, 0, 0)
	duplicate.Response, duplicate.Tools = start.Response, []insight.Tool{a}
	if err := db.write([]insight.Event{duplicate}); err != nil {
		t.Fatal(err)
	}
	newer, err := db.SessionCarryTrail(key, 6, start.ID)
	if err != nil || newer.NewResults != 2 || newer.ExistingResults != 2 || newer.Repeats != 0 {
		t.Fatal(newer, err)
	}
	got, err := db.SessionCarryTrail(key, 5, start.ID)
	want := []CarryItem{
		{Name: "read", Bytes: 120, Repeats: 2, RepeatedBytes: 240, NextID: "child", LastID: "last"},
		{Name: "edit", Bytes: 200, Repeats: 1, RepeatedBytes: 200, NextID: "child", LastID: "child"},
		{Name: "unknown", Bytes: 500},
	}
	if err != nil || got.Partial || got.NewResults != 3 || got.ExistingResults != 1 || got.Repeats != 3 ||
		got.UnknownRepeats != 0 || got.RepeatBytes != 440 || !slices.Equal(got.Items, want) {
		t.Fatal(got, err)
	}
	if raw, err := json.Marshal(got); err != nil || strings.Contains(string(raw), "private") {
		t.Fatal(string(raw), err)
	}
	existing, err := db.SessionCarryTrail(key, 5, child.ID)
	if err != nil || existing.ExistingResults != 3 || existing.NewResults != 0 || existing.Repeats != 0 || len(existing.Items) != 0 {
		t.Fatal(existing, err)
	}
	for _, tc := range []struct {
		key  string
		snap int64
		id   string
	}{
		{"", 5, "start"}, {key, 5, ""}, {key, 0, "start"}, {key, -1, "start"},
		{key, 7, "start"}, {key, 5, "other"}, {key, 5, "late"}, {key, 6, "child"}, {key, 5, "missing"},
	} {
		if _, err := db.SessionCarryTrail(tc.key, tc.snap, tc.id); err == nil {
			t.Fatal(tc)
		}
	}
}

func TestSessionCarryTrailIncomplete(t *testing.T) {
	a := insight.Tool{ID: "a", Name: "read", Result: "a", Bytes: 100}
	b := insight.Tool{ID: "b", Name: "read", Result: "b"}
	start := pairEvent("start", 1, 0, 0)
	start.Tools = []insight.Tool{a, b}
	next := pairEvent("next", 2, 0, 0)
	a.Name, a.Bytes = "write", 105
	next.Tools = []insight.Tool{b, a}
	last := pairEvent("last", 3, 0, 0)
	a.Name, a.Bytes = "read", 100
	last.Tools = []insight.Tool{a}
	db, key := recheckStore(t, start, next, last)
	got, err := db.SessionCarryTrail(key, 3, start.ID)
	want := []CarryItem{
		{Name: "unknown", Repeats: 2, NextID: "next", LastID: "last"},
		{Name: "read", Repeats: 1, NextID: "next", LastID: "next"},
	}
	if err != nil || got.Repeats != 3 || got.UnknownRepeats != 3 || got.RepeatBytes != 0 || !slices.Equal(got.Items, want) {
		t.Fatal(got, err)
	}
	missing := pairEvent("legacy", 0, 0, 0)
	if err := db.write([]insight.Event{missing}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.db.Exec("UPDATE calls SET event=json_remove(event,'$.Tools') WHERE id='legacy'"); err != nil {
		t.Fatal(err)
	}
	if got, err := db.SessionCarryTrail(key, 4, start.ID); err != nil || !got.Partial || got.NewResults != 2 {
		t.Fatal(got, err)
	}
}

func TestSessionCarryTrailBounds(t *testing.T) {
	start := pairEvent("start", 0, 0, 0)
	for i := range 4 {
		start.Tools = append(start.Tools, insight.Tool{ID: fmt.Sprint(i), Result: "r", Bytes: i + 1})
	}
	events := []insight.Event{start}
	for i := range 1000 {
		e := pairEvent(fmt.Sprint(i), int64(i+1), 0, 0)
		for j := range 10 {
			e.Tools = append(e.Tools, insight.Tool{ID: fmt.Sprintf("call-%d-%d", i, j), Result: "r", Bytes: 1})
		}
		events = append(events, e)
	}
	last := pairEvent("last", 1001, 0, 0)
	last.Tools = start.Tools
	events = append(events, last)
	db, key := recheckStore(t, events...)
	got, err := db.SessionCarryTrail(key, int64(len(events)), start.ID)
	if err != nil || !got.Partial || got.NewResults != 4 || got.Repeats != 4 || got.RepeatBytes != 10 ||
		len(got.Items) != 3 || got.Items[0].Bytes != 4 || got.Items[2].Bytes != 2 {
		t.Fatal(got, err)
	}
}

func TestSessionCarryTrailCoverage(t *testing.T) {
	a := insight.Tool{ID: "a", Result: "result", Bytes: 10}
	blank := pairEvent("empty", 1, 0, 0)
	start := pairEvent("start", 2, 0, 0)
	start.Tools = []insight.Tool{a}
	truncated := pairEvent("truncated", 3, 0, 0)
	truncated.Tools = slices.Repeat([]insight.Tool{a}, 128)
	incomplete := pairEvent("incomplete", 4, 0, 0)
	incomplete.Tools = []insight.Tool{{ID: "missing-result"}, {Result: "missing-id"}}
	noDigest := pairEvent("no-digest", 5, 0, 0)
	noDigest.Inbound = insight.Measure([]byte(`{"input":[{"type":"function_call_output","output":"sample"}]}`))
	for _, e := range []insight.Event{truncated, incomplete, noDigest} {
		db, key := recheckStore(t, blank, start, e)
		got, err := db.SessionCarryTrail(key, 2, blank.ID)
		if err != nil || got.Partial || got.NewResults+got.ExistingResults != 0 {
			t.Fatal(got, err)
		}
		got, err = db.SessionCarryTrail(key, 3, start.ID)
		if err != nil || !got.Partial || got.NewResults != 1 || got.Repeats > 1 || (got.Repeats == 1) != (e.ID == "truncated") {
			t.Fatal(e.ID, got, err)
		}
	}
}
