package metering

import (
	"github.com/yyy144250/seikogw/internal/insight"
	"strconv"
	"testing"
)

func TestRollup(t *testing.T) {
	var b Breakdown
	for i := 1; i <= 15; i++ {
		b.Add(strconv.Itoa(i), insight.Event{Known: true, Priced: true, Cost: float64(i)}, true)
	}
	b.Add("skip", insight.Event{RelayOnly: true}, true)
	r := b.Report()
	if r.Delta != 120 || r.Other != 120 || r.Remaining != 6 || r.After.Requests != 15 || r.Groups[0].Name != "15" {
		t.Fatal(r)
	}
	var z Totals
	z.Add(insight.Event{Known: true, Input: 10, Cached: 2, Output: 3, Path: "local", Priced: true, Cost: 12})
	if z.Priced != 0 || z.Cost != 0 || z.Input+z.Output != 13 || z.ReadReported != 1 {
		t.Fatal(z)
	}
}
