package agentdata

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/store"
)

func TestOptimizationScope(t *testing.T) {
	day := store.Today(now).From
	tools := []insight.Tool{{ID: private, Result: private, Name: private, Bytes: 8000}}
	db := seed(t,
		insight.Event{ID: private, At: day - 1, Session: private, Tools: tools},
		insight.Event{ID: private + "b", At: day + 1, Session: private, Tools: tools, Known: true, Input: 4000, Priced: true, Cost: 7},
		insight.Event{ID: "other", At: day + 2, Session: "second", Known: true, Input: 1000, Tools: tools},
		insight.Event{ID: "other-2", At: day + 3, Session: "second", Tools: tools},
	)
	r := New(db, false)
	list, err := r.Sessions(now)
	if err != nil || len(list.Top) != 2 || list.Top[0].Opportunity != nil ||
		list.Top[1].Opportunity == nil || list.Top[1].Opportunity.RepeatedBytes != 8000 {
		t.Fatal(list, err)
	}
	checkPrivate(t, list)
	full, err := r.Review(list.Top[0].Ref)
	if err != nil || full.Opportunity == nil || full.Opportunity.RepeatedBytes != 8000 || full.Opportunity.Hits != 1 {
		t.Fatal(full, err)
	}
	checkPrivate(t, full)
}

func TestOptimizationProjection(t *testing.T) {
	o := &store.CostOpportunity{ID: private, PreviousID: private, Part: private, Kind: private,
		BeforeRate: .75, AfterRate: 0, Before: 2048, After: 4096, DeltaBytes: 135, Hits: 1, Samples: 4}
	if optimization(nil) != nil || optimization(o) != nil {
		t.Fatal("exposed unknown evidence")
	}
	o.Kind = "input_growth"
	growth := optimization(o)
	checkPrivate(t, growth)
	if growth.Part != "" || growth.DeltaBytes != 0 || growth.Action != "narrow_context" || growth.BeforeTokens != 2048 || growth.AfterRate != nil {
		t.Fatal(growth)
	}
	o.Part = "tools"
	if opt := optimization(o); opt.Part != "tools" || opt.Action != "load_tools_on_demand" || opt.DeltaBytes != 135 {
		t.Fatal(opt)
	}
	o.Kind = "cache_drop"
	cache := optimization(o)
	checkPrivate(t, cache)
	data, err := json.Marshal(cache)
	if err != nil || !strings.Contains(string(data), `"after_cache_fraction":0`) || strings.Contains(string(data), "tokens") || cache.Pairs != 4 {
		t.Fatal(string(data), err)
	}
}
