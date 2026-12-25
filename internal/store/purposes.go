package store

import (
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
	"slices"
	"strconv"
)

type PurposeUsage struct {
	Count, Failures, Unconfirmed, Canceled int
	Totals                                 metering.Totals
}
type purposeBreakdown struct {
	groups  map[string]*PurposeUsage
	choices map[string]map[string]bool
}

func usageKind(e *insight.Event) string {
	switch e.Purpose {
	case "ordinary", "title", "description", "suggestion", "safety", "approval", "review", "compact", "memory", "subagent":
		return e.Purpose
	}
	return "unknown"
}

// Accumulate before pagination. Drill-down uses the same predicates and watermark.
func (b *purposeBreakdown) match(q ActivityQuery, e *insight.Event) bool {
	if !q.WithPurposes && q.Purpose == "" && q.Provider == "" && q.Account == "" && q.Model == "" {
		return true
	}
	p := usageKind(e)
	provider := strconv.FormatInt(e.Provider, 10)
	if q.WithPurposes {
		if b.groups == nil {
			b.groups = map[string]*PurposeUsage{}
			b.choices = map[string]map[string]bool{}
		}
		for k, v := range map[string]string{"Model": e.Model, "Provider": provider, "Account": e.AccountRef, "Client": e.Client, "Project": e.Project} {
			if v == "" {
				continue
			}
			if b.choices[k] == nil {
				b.choices[k] = map[string]bool{}
			}
			if len(b.choices[k]) < 250 {
				b.choices[k][v] = true
			}
		}
	}
	if q.Purpose != "" && q.Purpose != p || q.Provider != "" && q.Provider != provider || q.Account != "" && q.Account != e.AccountRef || q.Model != "" && q.Model != e.Model {
		return false
	}
	if q.WithPurposes {
		u := b.groups[p]
		if u == nil {
			u = &PurposeUsage{}
			b.groups[p] = u
		}
		u.Count++
		u.Totals.Add(*e)
		switch e.Outcome {
		case "failure":
			u.Failures++
		case "unknown":
			u.Unconfirmed++
		case "canceled":
			u.Canceled++
		}
	}
	return true
}
func (b *purposeBreakdown) report() (map[string]*PurposeUsage, map[string][]string) {
	if b.groups == nil {
		return nil, nil
	}
	choices := map[string][]string{}
	for key, values := range b.choices {
		for value := range values {
			choices[key] = append(choices[key], value)
		}
		slices.Sort(choices[key])
	}
	return b.groups, choices
}
