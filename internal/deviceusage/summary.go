// Package deviceusage handles offline snapshots. It never serializes raw events.
package deviceusage

import (
	"errors"

	"github.com/google/uuid"
)

type Totals struct {
	Requests, Attempts, Known, Tokens, Priced int64
	Cost                                      float64
}

func (t *Totals) Add(x Totals) {
	t.Requests += x.Requests
	t.Attempts += x.Attempts
	t.Known += x.Known
	t.Tokens += x.Tokens
	t.Priced += x.Priced
	t.Cost += x.Cost
}

type Bucket struct {
	Hour   int
	Origin string
	Totals
}

// One complete UTC day per exit. A new revision replaces even deleted buckets.
type Snapshot struct {
	Version  int
	Exit     string
	Day      string
	Revision int64
	Buckets  []Bucket
}

type Day map[string]Snapshot

func (d Day) Merge(day string, s Snapshot) (bool, error) {
	invalid := errors.New("无法合并，请核对日期、版本和用量数据")
	if s.Version != 1 || s.Day != day || !validID(s.Exit) || s.Revision < 1 || s.Buckets == nil || len(s.Buckets) > 2400 {
		return false, invalid
	}
	type key struct {
		origin string
		hour   int
	}
	seen := map[key]bool{}
	for _, b := range s.Buckets {
		k := key{b.Origin, b.Hour}
		if !validID(b.Origin) || b.Hour < 0 || b.Hour >= 24 || seen[k] || !b.Totals.valid() {
			return false, invalid
		}
		seen[k] = true
	}
	if s.Revision <= d[s.Exit].Revision {
		return false, nil
	}
	d[s.Exit] = s
	return true, nil
}

func (t Totals) valid() bool {
	return t.Requests > 0 && t.Requests <= 1e8 && t.Attempts >= 0 && t.Attempts <= 1e10 &&
		t.Known >= 0 && t.Known <= t.Requests && t.Tokens >= 0 && t.Tokens <= 1e14 &&
		t.Priced >= 0 && t.Priced <= t.Requests && t.Cost >= 0 && t.Cost <= 1e10 &&
		(t.Known != 0 || t.Tokens == 0) && (t.Priced != 0 || t.Cost == 0)
}

func validID(id string) bool {
	v, e := uuid.Parse(id)
	return e == nil && v != uuid.Nil && v.String() == id
}

func (d Day) Report(byOrigin bool) map[string]Totals {
	out := map[string]Totals{}
	for id, s := range d {
		if !byOrigin {
			out[id] = Totals{}
		}
		for _, b := range s.Buckets {
			key := id
			if byOrigin {
				key = b.Origin
			}
			t := out[key]
			t.Add(b.Totals)
			out[key] = t
		}
	}
	return out
}
