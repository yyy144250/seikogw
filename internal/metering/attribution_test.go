package metering

import (
	"github.com/yyy144250/seikogw/internal/insight"
	"testing"
)

func TestAttributionIsDisjoint(t *testing.T) {
	rows := []insight.Event{
		{ID: "failed-title", Status: 502, Purpose: "title", Known: true, Priced: true, Input: 500, Cached: 400, Output: 50, Cost: .25, Attempts: 2},
		{ID: "sub", Status: 502, Provider: -2, Known: true, Priced: true, Cost: 100, Input: 700},
		{ID: "missing", Status: 502, Priced: true, Cost: 99},
		{ID: "canceled", Status: 499, Purpose: "ordinary", Known: true, CacheReported: true},
		{ID: "aux", Status: 200, Purpose: "title", Known: true, Input: 20, Cached: 30},
		{ID: "unknown", Status: 200, Priced: true, Known: true},
		{ID: "ordinary", Purpose: "ordinary", Status: 200},
		{ID: "local", Path: "local", Known: true, Input: 900},
		{ID: "relay", RelayOnly: true, Known: true, Input: 900},
	}
	a := Attribution{}
	for i := range rows {
		a.Observe(&rows[i])
	}
	out := a.Report()
	if len(out) != 5 || out[0].Kind != "failure" || out[0].CostID != "failed-title" || out[0].PeakID != "sub" {
		t.Fatal(out)
	}
	f := out[0]
	if x := f.Totals; x.Requests != 3 || x.Known != 2 || x.Input+x.Output != 1250 || x.Priced != 1 || x.Cost != .25 || x.Subscription != 1 || x.Retries != 1 || f.Cache.Read != 400 || f.Cache.Input != 500 {
		t.Fatal(f)
	}
	if a["canceled"].Cache.Zero != 1 || a["auxiliary"].Cache.Conflicts != 1 || a["unknown"].CostID != "unknown" || a["ordinary"].PeakID != "" {
		t.Fatal(out)
	}
}
