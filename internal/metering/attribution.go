package metering

import (
	"cmp"
	"slices"

	"github.com/yyy144250/seikogw/internal/insight"
)

// Attribution partitions requests once. A failed title request belongs to
// failure only. Unknown usage never qualifies for either peak.
type Attribution map[string]*Spend

type Spend struct {
	Kind           string
	Totals         Totals
	Cache          CacheSample
	PeakID, CostID string
	PeakTokens     int64
	PeakCost       float64
}

func (s *Spend) Observe(e *insight.Event) {
	if e.RelayOnly || e.Path == "local" {
		return
	}
	s.Totals.Add(*e)
	s.Cache.add(e)
	if !e.Known {
		return
	}
	if tokens := e.Input + e.Output; s.PeakID == "" || tokens > s.PeakTokens {
		s.PeakID, s.PeakTokens = e.ID, tokens
	}
	if e.Priced && e.Provider != -2 && e.SourceKind != "subscription" && (s.CostID == "" || e.Cost > s.PeakCost) {
		s.CostID, s.PeakCost = e.ID, e.Cost
	}
}

func (a Attribution) Observe(e *insight.Event) {
	if e.RelayOnly || e.Path == "local" {
		return
	}
	k := e.Result()
	if k != "failure" && k != "canceled" {
		switch e.PurposeKind() {
		case "ordinary":
			k = "ordinary"
		case "unknown":
			k = "unknown"
		default:
			k = "auxiliary"
		}
	}
	if a[k] == nil {
		a[k] = &Spend{Kind: k}
	}
	a[k].Observe(e)
}

// RankSpend keeps priced and metered rankings independent. Exclude missing
// measurements entirely from leader lists but retain them in breakdowns.
func RankSpend(rows []Spend, byCost bool) {
	slices.SortFunc(rows, func(x, y Spend) int {
		a, b := x.Totals, y.Totals
		if byCost {
			if n := cmp.Compare(b.Cost, a.Cost); n != 0 {
				return n
			}
		}
		return cmp.Or(cmp.Compare(b.Input+b.Output, a.Input+a.Output), cmp.Compare(b.Requests, a.Requests), cmp.Compare(x.Kind, y.Kind))
	})
}

func (a Attribution) Report() []Spend {
	out := make([]Spend, 0, len(a))
	for _, s := range a {
		out = append(out, *s)
	}
	RankSpend(out, false)
	return out
}
