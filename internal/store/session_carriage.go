package store

import (
	"cmp"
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

type resultKey struct{ id, digest string }
type carriers struct {
	first, last string
	n, size     int
	conflict    bool
}
type carriageIndex struct {
	results map[resultKey]*carriers
	partial bool
}

// Session review visits calls in start order. Multiple copies in one
// request count as one carrier, even when separated by other tools.
func (c *carriageIndex) add(e *insight.Event) {
	if len(e.Tools) >= 128 {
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
		if item.last != e.ID {
			item.last = e.ID
			item.n++
		}
	}
}

func (c *carriageIndex) report() Carriage {
	r := Carriage{Partial: c.partial}
	for _, v := range c.results {
		if v.n < 2 {
			continue
		}
		n := v.n - 1
		r.Count += n
		var repeated int64
		if v.conflict {
			r.Unknown += n
		} else {
			repeated = int64(n) * int64(v.size)
			r.Bytes += repeated
		}
		if r.FirstID == "" || cmp.Or(cmp.Compare(repeated, r.SampleBytes), cmp.Compare(n, r.SampleCount), cmp.Compare(r.FirstID, v.first), cmp.Compare(r.RepeatID, v.last)) > 0 {
			r.FirstID, r.RepeatID = v.first, v.last
			r.SampleCount, r.SampleBytes = n, repeated
		}
	}
	return r
}
