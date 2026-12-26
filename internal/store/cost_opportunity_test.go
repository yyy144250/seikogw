package store

import (
	"path/filepath"
	"testing"

	"github.com/yyy144250/seikogw/internal/insight"
)

func TestCostOpportunityPriority(t *testing.T) {
	growth := SessionFinding{Kind: "input_growth", ID: "b", PreviousID: "a", Hits: 1, Samples: 3, Before: 1024, After: 2048, Part: "messages", DeltaBytes: 3000}
	drop := SessionFinding{Kind: "cache_drop", ID: "c", PreviousID: "b", Hits: 1, Samples: 2, Before: 1536, After: 1024, BeforeRate: .75, AfterRate: .5, Part: "tools", DeltaBytes: -12}
	c := Carriage{Count: 4, Bytes: 6000, SampleCount: 2, SampleBytes: 4096, FirstID: "a", RepeatID: "c", Partial: true}
	for _, fs := range [][]SessionFinding{{growth, drop}, {drop, growth, growth}} {
		want := CostOpportunity{Kind: "tool_carry", ID: "c", PreviousID: "a", Hits: 2, Bytes: 4096, Partial: true}
		if got := chooseOpportunity(fs, c); got == nil || *got != want {
			t.Fatal(got)
		}
		// The threshold applies to one result, even when the sum across results is higher.
		small := c
		small.SampleBytes = 4094
		want = CostOpportunity{Kind: "input_growth", ID: "b", PreviousID: "a", Hits: 1, Samples: 3, Before: 1024, After: 2048, Part: "messages", DeltaBytes: 3000}
		if got := chooseOpportunity(fs, small); got == nil || *got != want {
			t.Fatal(got)
		}
	}
	want := CostOpportunity{Kind: "cache_drop", ID: "c", PreviousID: "b", Hits: 1, Samples: 2, Before: 1536, After: 1024, BeforeRate: .75, AfterRate: .5, Part: "tools", DeltaBytes: -12}
	if got := chooseOpportunity([]SessionFinding{drop}, Carriage{}); got == nil || *got != want {
		t.Fatal(got)
	}
	drop.Part = "private-data"
	if got := chooseOpportunity([]SessionFinding{drop}, Carriage{}); got == nil || got.Part != "" || got.DeltaBytes != 0 {
		t.Fatal(got)
	}
}

func TestCostOpportunityNeedsEvidence(t *testing.T) {
	for _, f := range []SessionFinding{
		{Kind: "auxiliary", ID: "b", Hits: 5, Samples: 8},
		{Kind: "failed_usage", ID: "b", Hits: 2, Samples: 3, After: 99999},
		{Kind: "private-data", ID: "b", PreviousID: "a", Hits: 1, Samples: 1, Before: 1024, After: 99999},
		{Kind: "input_growth", ID: "b", Hits: 1, Samples: 1, Before: 1024, After: 2048},
		{Kind: "input_growth", ID: "b", PreviousID: "a", Hits: 2, Samples: 1, Before: 1024, After: 2048},
	} {
		if got := chooseOpportunity([]SessionFinding{f}, Carriage{}); got != nil {
			t.Fatal(got)
		}
	}
	for _, c := range []Carriage{
		{Count: 2, Unknown: 2, FirstID: "a", RepeatID: "c", SampleCount: 2},
		{Count: 1, FirstID: "a", RepeatID: "a", SampleBytes: 8192, SampleCount: 1},
		{Count: 1, FirstID: "a", RepeatID: "b", SampleBytes: 4095, SampleCount: 1},
	} {
		if got := chooseOpportunity(nil, c); got != nil {
			t.Fatal(got)
		}
	}
}

func TestCostOpportunityPairThresholds(t *testing.T) {
	for _, tc := range []struct {
		input, cached, next, read int64
		want                      string
	}{
		{1000, 0, 2023, 0, ""}, // doubled but added fewer than 1024 tokens
		{1500, 0, 2999, 0, ""}, // added 1024 or more but did not double
		{1500, 0, 3000, 0, "input_growth"},
		{999, 999, 1000, 0, ""},
		{1000, 750, 1201, 0, ""},
		{1000, 750, 1200, 601, ""},
		{1000, 750, 1200, 600, "cache_drop"},
	} {
		a := pairEvent("a", 1, tc.input, tc.cached)
		b := pairEvent("b", 20, tc.next, tc.read)
		var obs sessionObservations
		obs.add(&a)
		obs.add(&b)
		got := chooseOpportunity(obs.report(), Carriage{})
		if got == nil && tc.want != "" || got != nil && got.Kind != tc.want {
			t.Fatal(tc, got)
		}
	}
}

func TestCostOpportunitySnapshot(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	a, b := pairEvent("a", 1, 1000, 800), pairEvent("b", 20, 2024, 0)
	tool := insight.Tool{ID: "private-call", Result: "private-result", Bytes: 4096}
	a.Tools = []insight.Tool{tool, tool}
	if err := db.write([]insight.Event{a, b}); err != nil {
		t.Fatal(err)
	}
	list, err := db.Sessions(SessionQuery{Request: "a"})
	if err != nil || list.Total != 1 {
		t.Fatal(err, list)
	}
	c := pairEvent("c", 40, 2024, 0)
	c.Tools = []insight.Tool{tool, tool}
	if err := db.write([]insight.Event{c}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		snap int64
		want CostOpportunity
	}{
		{list.Snapshot, CostOpportunity{Kind: "input_growth", PreviousID: "a", ID: "b", Hits: 1, Samples: 1, Before: 1000, After: 2024}},
		{0, CostOpportunity{Kind: "tool_carry", PreviousID: "a", ID: "c", Hits: 1, Bytes: 4096}},
	} {
		r, err := db.SessionReview(list.Rows[0].Key, tc.snap)
		if err != nil || r.Opportunity == nil || *r.Opportunity != tc.want {
			t.Fatal(err, r.Opportunity)
		}
	}
}
