package store

import (
	"fmt"
	"slices"
	"testing"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/requestshape"
)

func TestContextAdviceAnchors(t *testing.T) {
	var g sessionEvidence
	for i := range 5 {
		e := insight.Event{ID: fmt.Sprint(i), At: int64(10*i + 1), DurationMS: 1}
		e.Inbound = &requestshape.Shape{Version: requestshape.Version, Total: 100, Other: 100}
		if i > 0 {
			e.Inbound.Total += 65536
			e.Inbound.Results = 65536
			e.Tools = []insight.Tool{{ID: "x", Result: "digest", Bytes: 65536}}
		}
		g.add(&e)
	}
	r := g.context(g.carriage.report())
	want := []ContextAdvice{{Kind: "carry", Target: "results"}, {Kind: "spike", Target: "results"}, {Kind: "recurring", Target: "results"}}
	if !slices.Equal(r.Coach, want) || r.Repeated[r.Coach[0].Carrier].RepeatID != "4" || r.Growth.Spike.Index != 2 || r.Pattern.Hits != 4 {
		t.Fatal(r)
	}
}

func TestContextAdvicePriority(t *testing.T) {
	r := ContextReport{Repeated: []ToolCarrier{
		{Bytes: 100000, Repeats: 1, RepeatedBytes: 100000},
		{Bytes: 16384, Repeats: 2, RepeatedBytes: 32768},
	}, Partial: true}
	r.Growth.Spike = &requestshape.Spike{State: requestshape.SpikeReverted, Change: requestshape.Change{Part: "other"}}
	r.Pattern = &requestshape.Pattern{Part: "tools", Hits: 7}
	want := []ContextAdvice{{Kind: "carry", Target: "results", Carrier: 1}, {Kind: "recurring", Target: "tools"}, {Kind: "spike", Target: "total"}}
	if got := contextAdvice(r); !slices.Equal(got, want) {
		t.Fatal(got)
	}
	r.Growth.Spike.Part = ""
	if got := contextAdvice(r); !slices.Equal(got, want) {
		t.Fatal(got)
	}
}

func TestContextAdviceMinimumEvidence(t *testing.T) {
	for _, tt := range []struct {
		size, n int64
		ok      bool
	}{
		{4095, 3, false}, {4096, 3, true}, {16383, 2, false}, {16384, 2, true}, {100000, 1, false}, {0, 4, false},
	} {
		r := ContextReport{Repeated: []ToolCarrier{{Bytes: tt.size, Repeats: int(tt.n), RepeatedBytes: tt.size * tt.n}}}
		if got := contextAdvice(r); (len(got) > 0) != tt.ok {
			t.Fatal(tt, got)
		}
	}
	var g sessionEvidence
	for i := range 4 {
		g.add(&insight.Event{ID: fmt.Sprint(i), Tools: []insight.Tool{{ID: "x", Result: "digest", Bytes: 20000 + i}}})
	}
	if r := g.context(g.carriage.report()); len(r.Coach) != 0 {
		t.Fatal(r)
	}
}
