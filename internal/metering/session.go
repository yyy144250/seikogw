package metering

import "github.com/yyy144250/seikogw/internal/insight"

// SessionBilling explains stored estimates. Each event is one request even when
// a protocol fallback or retry produced multiple attempts.
type SessionBilling struct {
	Cache, SubscriptionCache        CacheSample
	Input, Read, Output             Charge
	Unexplained                     float64
	NoPrice, Incomplete, Comparable int64
	ReadDelta                       float64
}

type Charge struct {
	Tokens, Samples int64
	Amount          float64
}

func (c *Charge) add(tokens int64, rate float64) {
	c.Samples++
	c.Tokens += tokens
	c.Amount += float64(tokens) * rate / 1e6
}

type CacheSample struct {
	Samples, Zero, Missing, Conflicts int64
	Read, Input                       int64
	Ratio                             *float64
}

// Even when a gateway normalizes impossible sub-counts to the input/output
// bounds, the original audit conflict still rules out a cache comparison.
func UsageConflict(e *insight.Event) bool {
	return e.Audit != nil && (e.Audit.Invalid || e.Audit.TotalMismatch) ||
		e.Input < 0 || e.Output < 0 || e.Cached < 0 || e.Cached > e.Input ||
		e.CacheWrite != nil && (*e.CacheWrite < 0 || *e.CacheWrite > e.Input-e.Cached) ||
		e.Reasoning < 0 || e.Reasoning > e.Output
}

func CacheReported(e *insight.Event) bool {
	return e.Known && (e.CacheReported || e.Cached > 0) && !UsageConflict(e)
}

func (c *CacheSample) add(e *insight.Event) {
	switch {
	case UsageConflict(e):
		c.Conflicts++
	case !CacheReported(e):
		c.Missing++
	default:
		c.Samples++
		if e.Cached == 0 {
			c.Zero++
		}
		c.Read += e.Cached
		c.Input += e.Input
		if c.Input > 0 {
			if c.Ratio == nil {
				c.Ratio = new(float64)
			}
			*c.Ratio = float64(c.Read) / float64(c.Input)
		}
	}
}

func (b *SessionBilling) Add(e *insight.Event) {
	if e.RelayOnly || e.Path == "local" {
		return
	}
	b.Cache.add(e)
	var t Totals
	t.Add(*e)
	if t.Subscription > 0 {
		b.SubscriptionCache.add(e)
		return
	}
	if !e.Known {
		return
	}
	p := e.Price
	missing := p.Input < 0 || p.Cache < 0 || p.Output < 0 || p == (insight.Price{})
	if t.Priced == 0 || missing {
		b.NoPrice++
	}
	if t.Priced == 0 {
		return
	}
	if missing || UsageConflict(e) {
		b.Incomplete++
		b.Unexplained += e.Cost
		return
	}
	// Output remains independently observable when cache reads are missing.
	b.Output.add(e.Output, p.Output)
	if !CacheReported(e) {
		b.Incomplete++
		b.Unexplained += e.Cost - p.Estimate(0, 0, e.Output)
		return
	}
	b.Input.add(e.Input-e.Cached, p.Input)
	b.Read.add(e.Cached, p.Cache)
	b.Unexplained += e.Cost - p.Estimate(e.Input, e.Cached, e.Output)
	if p.Input > 0 {
		b.Comparable++
		b.ReadDelta += float64(e.Cached) * (p.Input - p.Cache) / 1e6
	}
}
