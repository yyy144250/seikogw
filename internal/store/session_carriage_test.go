package store

import (
	"encoding/json"
	"fmt"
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
