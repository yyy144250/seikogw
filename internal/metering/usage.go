// Package metering normalizes request observations without retaining bodies.
// A report has exactly one dataset. Native client logs can overlap gateway
// traffic, so callers must never sum the two without a shared request ID.
package metering

import (
	"cmp"
	"github.com/yyy144250/seikogw/internal/insight"
	"math"
	"slices"
)

type Totals struct {
	Requests, Known, Input, Output, Cached, ReadReported, WriteReported, Written int64
	Priced, Subscription, Retries, Failed                                        int64
	Cost                                                                         float64
}

func (t *Totals) Add(r insight.Event) {
	if r.RelayOnly {
		return
	}
	t.Requests++
	if r.Status >= 400 {
		t.Failed++
	}
	t.Retries += int64(max(0, r.Attempts-1))
	if r.Known {
		t.Known++
		t.Input += r.Input
		t.Output += r.Output
		if r.CacheReported || r.Cached > 0 {
			t.ReadReported++
			t.Cached += r.Cached
		}
		if r.CacheWrite != nil {
			t.WriteReported++
			t.Written += *r.CacheWrite
		}
	}
	switch {
	case r.SourceKind == "subscription" || r.Provider == -2:
		t.Subscription++
	case r.Known && r.Priced && r.Path != "local":
		t.Priced++
		t.Cost += r.Cost
	}
}

type Change struct {
	Before, After                 Totals
	Delta, Volume, Average, Other float64
}

func (c *Change) measure() {
	a, b := c.Before, c.After
	c.Delta = b.Cost - a.Cost
	if a.Priced == 0 || b.Priced == 0 {
		c.Other = c.Delta
		return
	}
	c.Volume = float64(b.Priced-a.Priced) * a.Cost / float64(a.Priced)
	c.Average = c.Delta - c.Volume
}

type Contribution struct {
	Name string
	Change
}
type Comparison struct {
	Change
	Groups    []Contribution
	Remaining float64
}
type Breakdown struct {
	total  Change
	groups map[string]*Change
}

func (b *Breakdown) Add(label string, r insight.Event, current bool) {
	if r.RelayOnly {
		return
	}
	if b.groups == nil {
		b.groups = map[string]*Change{}
	}
	if b.groups[label] == nil {
		b.groups[label] = new(Change)
	}
	if current {
		b.total.After.Add(r)
		b.groups[label].After.Add(r)
	} else {
		b.total.Before.Add(r)
		b.groups[label].Before.Add(r)
	}
}
func (b Breakdown) Report() Comparison {
	total := b.total
	total.measure()
	report := Comparison{Change: total, Groups: []Contribution{}, Remaining: total.Delta}
	for name, c := range b.groups {
		c.measure()
		report.Groups = append(report.Groups, Contribution{name, *c})
	}
	slices.SortFunc(report.Groups, func(a, b Contribution) int {
		if n := cmp.Compare(math.Abs(b.Delta), math.Abs(a.Delta)); n != 0 {
			return n
		}
		return cmp.Compare(a.Name, b.Name)
	})
	report.Groups = report.Groups[:min(12, len(report.Groups))]
	for _, v := range report.Groups {
		report.Remaining -= v.Delta
	}
	return report
}
