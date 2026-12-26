package store

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/yyy144250/seikogw/internal/insight"
)

func TestCarriageAcrossRequests(t *testing.T) {
	a := insight.Tool{ID: "private-a", Result: "private-result", Bytes: 300}
	b := a
	b.ID = "private-b"
	changed := a
	changed.Result = "private-new"
	unknown := a
	unknown.Bytes = 0
	var c carriageIndex
	for i, tools := range [][]insight.Tool{{a, b, a}, {b, changed, a, b}, {b, unknown}} {
		c.add(&insight.Event{ID: fmt.Sprint(i), Tools: tools})
	}
	r := c.report()
	raw, _ := json.Marshal(r)
	if r.Count != 4 || r.Bytes != 600 || r.Unknown != 2 || r.SampleCount != 2 || r.SampleBytes != 600 || r.FirstID != "0" || r.RepeatID != "2" || strings.Contains(string(raw), "private") {
		t.Fatal(r)
	}
}

func TestCarriageBound(t *testing.T) {
	var c carriageIndex
	for i := range 10001 {
		c.add(&insight.Event{ID: "first", Tools: []insight.Tool{{ID: fmt.Sprint(i), Result: "r", Bytes: 4}}})
	}
	c.add(&insight.Event{ID: "again", Tools: []insight.Tool{{ID: "0", Result: "r", Bytes: 4}}})
	if r := c.report(); !r.Partial || r.Count != 1 || r.Bytes != 4 || len(c.results) != 10000 {
		t.Fatal(r)
	}
}

func TestCarriageLeaders(t *testing.T) {
	// The same output from separate calls and a changed output for the
	// same call must not be pooled. A duplicate within a request is free.
	a := insight.Tool{ID: "private-a", Name: "read", Action: "private-args", Result: "private-result", Bytes: 200}
	b := insight.Tool{ID: "private-b", Name: "write", Result: a.Result, Bytes: 200}
	changed := a
	changed.Result = "private-changed"
	x := insight.Tool{ID: "private-x", Name: "Z", Result: "private-x", Bytes: 400}
	y := insight.Tool{ID: "private-y", Name: "A", Result: "private-y", Bytes: 400}
	once := insight.Tool{ID: "private-once", Name: "large", Result: "private-once", Bytes: 9999}
	var c carriageIndex
	c.add(&insight.Event{ID: "first", Tools: []insight.Tool{a, b, once, a, once, x, y}})
	c.add(&insight.Event{ID: "middle", Tools: []insight.Tool{x, a, y, b, changed, x}})
	c.add(&insight.Event{ID: "last", Tools: []insight.Tool{a, a}})
	want := []ToolCarrier{
		{Name: "read", FirstID: "first", RepeatID: "last", Bytes: 200, RepeatedBytes: 400, Repeats: 2},
		{Name: "A", FirstID: "first", RepeatID: "middle", Bytes: 400, RepeatedBytes: 400, Repeats: 1},
		{Name: "Z", FirstID: "first", RepeatID: "middle", Bytes: 400, RepeatedBytes: 400, Repeats: 1},
	}
	for range 10 {
		got := c.leaders()
		if !slices.Equal(got, want) {
			t.Fatal(got)
		}
		raw, err := json.Marshal(got)
		if err != nil || strings.Contains(string(raw), "private") {
			t.Fatal(err, string(raw))
		}
		r := c.report()
		if r.Count != 5 || r.Bytes != 1400 || r.SampleCount != got[0].Repeats || r.SampleBytes != got[0].RepeatedBytes ||
			r.FirstID != got[0].FirstID || r.RepeatID != got[0].RepeatID {
			t.Fatal(r)
		}
	}
}

func TestCarriageLeaderEvidence(t *testing.T) {
	for _, tc := range []struct {
		first, next, last string
		conflict          bool
		want              string
	}{
		{"", "unknown", "other", false, "unknown"},
		{"unknown", "read_file", "", false, "read_file"},
		{"read", "write", "read", false, "unknown"},
		{"read", "read", "read", true, "unknown"},
		{"/private/path", "<script>", strings.Repeat("x", 97), false, "unknown"},
	} {
		var c carriageIndex
		for i, name := range []string{tc.first, tc.next, tc.last} {
			tool := insight.Tool{ID: "call", Result: "digest", Name: name, Bytes: 4, Conflict: i == 1 && tc.conflict}
			c.add(&insight.Event{ID: fmt.Sprint(i), Tools: []insight.Tool{tool}})
		}
		if got := c.leaders(); len(got) != 1 || got[0].Name != tc.want {
			t.Fatal(tc, got)
		}
	}
}

func TestCarriageLeadersExcludeIncomplete(t *testing.T) {
	var c carriageIndex
	for i := range 2 {
		c.add(&insight.Event{ID: fmt.Sprint(i), Tools: []insight.Tool{
			{ID: "changed", Result: "a", Bytes: 4096 + i},
			{ID: "zero", Result: "b"},
			{ID: "missing", Bytes: 4096},
			{Result: "no-call", Bytes: 4096},
		}})
	}
	if got := c.leaders(); len(got) > 0 {
		t.Fatal(got)
	}
	r := c.report()
	if !r.Partial || r.Count != 2 || r.Unknown != 2 || r.Bytes != 0 || r.SampleCount != 1 || chooseOpportunity(nil, r) != nil {
		t.Fatal(r)
	}
}
