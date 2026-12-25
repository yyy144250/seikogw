package metering

import (
	"math"
	"testing"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/trace"
)

func TestSessionPriceAtRequest(t *testing.T) {
	write := int64(50)
	for _, status := range []int{405, 501} {
		e := insight.Event{
			Attempts: 2, Status: 200, Wire: &trace.Trace{Attempts: []trace.Attempt{{Status: status}, {Fallback: true, Status: 200}}},
			Input: 1000, Cached: 800, CacheReported: true, CacheWrite: &write, Output: 200, Reasoning: 80,
			Price: insight.Price{Input: 10, Cache: 1, Output: 20}, Known: true, Priced: true, Cost: 0.0068,
		}
		var b SessionBilling
		var t1 Totals
		t1.Add(e)
		b.Add(&e)
		if e.Result() != "success" || t1.Requests != 1 || t1.Retries != 1 || t1.Input+t1.Output != 1200 || t1.Cost != 0.0068 ||
			b.Input.Tokens != 200 || b.Input.Amount != 0.002 || b.Read.Tokens != 800 || b.Read.Amount != 0.0008 ||
			b.Output.Tokens != 200 || b.Output.Amount != 0.004 || b.Unexplained != 0 || b.ReadDelta != 0.0072 || *b.Cache.Ratio != 0.8 {
			t.Fatal(t1, b)
		}
		e.Status = 499
		e.Price.Input = 20
		e.Cost = 0.0088
		b.Add(&e)
		e.Status = 502
		e.Cost = 0.009
		b.Add(&e)
		if b.Comparable != 3 || b.Output.Amount != 0.012 || b.Input.Amount != 0.010 || math.Abs(b.Unexplained-0.0002) > 1e-12 {
			t.Fatal(b)
		}
	}
}

func TestSessionBillingCoverage(t *testing.T) {
	var b SessionBilling
	price := insight.Price{Input: 1, Output: 2}
	for _, e := range []insight.Event{
		{Known: true, Input: 100, Cached: 20, SourceKind: "subscription", Priced: true, Cost: 90},
		{Known: true, Input: 100, Cached: 0, CacheReported: true, Price: price, Priced: true, Cost: 0.0001},
		{Known: true, Input: 900, Output: 50, Price: price, Priced: true, Cost: 0.001}, // no cache evidence
		{Known: true, Input: 200, Cached: 80},                                          // no price, still valid cache evidence
		{Known: true, Input: 50, Cached: 10, Priced: true, Cost: 0.5, Price: price, Audit: &insight.Audit{Invalid: true}},
		{Known: true, Input: 20, Cached: 10, Priced: true, Cost: 0.3, Price: price, Audit: &insight.Audit{TotalMismatch: true}},
		{Known: true, Input: 10, Cached: 11, Price: price, Priced: true, Cost: 0.1},
		{Known: true, Input: 10, Output: 2, Reasoning: 3, Price: price, Priced: true, Cost: 0.1},
		{Known: true, Input: 4, Provider: -2, CacheReported: true, Audit: &insight.Audit{Invalid: true}},
		{Known: true, Input: 2, RelayOnly: true, CacheReported: true},
		{Known: false, Priced: true, Cost: 50},
	} {
		b.Add(&e)
	}
	c := b.Cache
	if c.Samples != 3 || c.Zero != 1 || c.Missing != 2 || c.Conflicts != 5 || c.Input != 400 || c.Read != 100 || *c.Ratio != 0.25 ||
		b.SubscriptionCache.Read != 20 || b.SubscriptionCache.Conflicts != 1 || b.SubscriptionCache.Samples != 1 ||
		b.Comparable != 1 || b.ReadDelta != 0 || b.NoPrice != 1 || b.Incomplete != 5 || b.Output.Samples != 2 || b.Output.Amount != 0.0001 || math.Abs(b.Unexplained-1.0009) > 1e-12 {
		t.Fatal(b)
	}
	var empty SessionBilling
	empty.Add(&insight.Event{Known: true, CacheReported: true})
	if empty.Cache.Zero != 1 || empty.Cache.Ratio != nil {
		t.Fatal(empty)
	}
}
