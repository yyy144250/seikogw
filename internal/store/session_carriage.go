package store

import (
	"cmp"
	"slices"

	"github.com/yyy144250/seikogw/internal/insight"
)

// Carriage counts identical JSON results present in separate requests. It
// makes no assumptions about execution, tokenization or caching.
type Carriage struct {
	Count, Unknown    int
	Bytes             int64
	Partial           bool
	FirstID, RepeatID string
	SampleCount       int
	SampleBytes       int64
}

// ToolCarrier describes one repeated result. Only the first and latest
// local request IDs leave the index. Bytes is the size of one JSON copy.
type ToolCarrier struct {
	Name, FirstID, RepeatID string
	Bytes, RepeatedBytes    int64
	Repeats                 int
}

type resultKey struct{ id, digest string }
type carriers struct {
	first, last, name string
	n, size           int
	conflict          bool
}
type carriageIndex struct {
	results map[resultKey]*carriers
	partial bool
}

// Session review visits calls in start order. Multiple copies in one
// request count as one carrier, even when separated by other tools.
func (c *carriageIndex) add(e *insight.Event) {
	// A measured output without a usable tool identity cannot be
	// matched across calls. Mirror the per-request carry trail.
	if len(e.Tools) >= 128 || (len(e.Tools) == 0 && e.Inbound != nil && e.Inbound.Results > 0) {
		c.partial = true
	}
	for _, t := range e.Tools {
		if t.ID == "" || t.Result == "" || e.ID == "" {
			c.partial = true
			continue
		}
		if c.results == nil {
			c.results = map[resultKey]*carriers{}
		}
		k := resultKey{t.ID, t.Result}
		item := c.results[k]
		if item == nil {
			if len(c.results) >= 10000 {
				c.partial = true
				continue
			}
			item = &carriers{first: e.ID, size: t.Bytes}
			c.results[k] = item
		}
		if item.size != t.Bytes || t.Bytes <= 0 {
			item.conflict = true
		}
		// An absent declaration may be filled later. Conflicts are permanent.
		name := t.DisplayName()
		if t.Conflict || name != "unknown" && item.name != "" && name != item.name {
			item.name = "unknown"
		} else if name != "unknown" {
			item.name = name
		}
		if item.last != e.ID {
			item.last = e.ID
			item.n++
		}
	}
}

func (v *carriers) sample() ToolCarrier {
	s := ToolCarrier{Name: cmp.Or(v.name, "unknown"), FirstID: v.first, RepeatID: v.last, Repeats: v.n - 1}
	if !v.conflict {
		s.Bytes = int64(v.size)
		s.RepeatedBytes = int64(s.Repeats) * s.Bytes
	}
	return s
}

// Keep the same tie breakers as the original single example in Carriage.
func compareCarriers(a, b ToolCarrier) int {
	return cmp.Or(cmp.Compare(b.RepeatedBytes, a.RepeatedBytes), cmp.Compare(b.Repeats, a.Repeats),
		cmp.Compare(a.FirstID, b.FirstID), cmp.Compare(a.RepeatID, b.RepeatID), cmp.Compare(a.Name, b.Name))
}

func (c *carriageIndex) leaders() []ToolCarrier {
	const limit = 3
	var top []ToolCarrier
	for _, v := range c.results {
		if v.n < 2 || v.conflict {
			continue
		}
		s := v.sample()
		if i, _ := slices.BinarySearchFunc(top, s, compareCarriers); i < limit {
			top = slices.Insert(top, i, s)
			top = top[:min(len(top), limit)]
		}
	}
	return top
}

func (c *carriageIndex) report() Carriage {
	r := Carriage{Partial: c.partial}
	var best ToolCarrier
	for _, v := range c.results {
		if v.n < 2 {
			continue
		}
		s := v.sample()
		r.Count += s.Repeats
		r.Bytes += s.RepeatedBytes
		if v.conflict {
			r.Unknown += s.Repeats
		}
		if compareCarriers(s, best) < 0 {
			best = s
		}
	}
	r.FirstID, r.RepeatID = best.FirstID, best.RepeatID
	r.SampleCount, r.SampleBytes = best.Repeats, best.RepeatedBytes
	return r
}
