package store

import (
	"cmp"
	"slices"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
)

const sessionTop = 5

type SessionGroup struct {
	Key     string
	Other   bool
	Exclude []string `json:",omitempty"`
	Totals  metering.Totals
	Share   *float64
}

// Exclude is the bounded complement of a particular ranking. The real empty
// model key means unobserved, and never doubles as the aggregate "other".
type SessionMatch struct {
	Dimension, Key string
	Exclude        []string
}

func (m SessionMatch) valid() bool {
	return (m.Dimension == "purpose" || m.Dimension == "model" || m.Dimension == "result") && len(m.Exclude) <= sessionTop+1
}

func (m SessionMatch) matches(e *insight.Event) bool {
	k := sessionField(m.Dimension, e)
	if len(m.Exclude) > 0 {
		return !slices.Contains(m.Exclude, k)
	}
	return m.Key == k
}

func sessionField(dim string, e *insight.Event) string {
	switch dim {
	case "purpose":
		return usageKind(e)
	case "model":
		// Entry aliases do not establish which upstream model was selected.
		return e.Upstream
	case "result":
		return e.Result()
	}
	return ""
}

type sessionGroups map[string]map[string]*metering.Totals

func (g sessionGroups) add(e *insight.Event) {
	for _, dim := range []string{"purpose", "model", "result"} {
		k := sessionField(dim, e)
		if g[dim] == nil {
			g[dim] = map[string]*metering.Totals{}
		}
		if g[dim][k] == nil {
			g[dim][k] = new(metering.Totals)
		}
		g[dim][k].Add(*e)
	}
}

func (g sessionGroups) report(total metering.Totals) map[string][]SessionGroup {
	out := make(map[string][]SessionGroup, 6)
	for dim, groups := range g {
		for _, metric := range []string{"tokens", "cost"} {
			out[dim+":"+metric] = rankSession(dim, metric, groups, total)
		}
	}
	return out
}

func rankSession(dim, metric string, groups map[string]*metering.Totals, total metering.Totals) []SessionGroup {
	value := func(t metering.Totals) float64 {
		if metric == "cost" {
			return t.Cost
		}
		return float64(t.Input + t.Output)
	}
	all := make([]SessionGroup, 0, len(groups))
	for k, v := range groups {
		all = append(all, SessionGroup{Key: k, Totals: *v})
	}
	slices.SortFunc(all, func(a, b SessionGroup) int {
		if n := cmp.Compare(value(b.Totals), value(a.Totals)); n != 0 {
			return n
		}
		if n := cmp.Compare(b.Totals.Requests, a.Totals.Requests); n != 0 {
			return n
		}
		return cmp.Compare(a.Key, b.Key)
	})
	shown := make([]SessionGroup, 0, sessionTop+2)
	remaining := SessionGroup{Other: true}
	top := 0
	for _, row := range all {
		unknown := dim == "model" && row.Key == "" || dim == "purpose" && row.Key == "unknown"
		if !unknown && top >= sessionTop {
			mergeSessionTotals(&remaining.Totals, row.Totals)
			continue
		}
		if !unknown {
			top++
		}
		shown = append(shown, row)
		remaining.Exclude = append(remaining.Exclude, row.Key)
	}
	if remaining.Totals.Requests > 0 {
		shown = append(shown, remaining)
	}
	if denom := value(total); denom > 0 {
		for i := range shown {
			share := value(shown[i].Totals) / denom
			shown[i].Share = &share
		}
	}
	return shown
}

func mergeSessionTotals(t *metering.Totals, u metering.Totals) {
	t.Requests += u.Requests
	t.Known += u.Known
	t.Input += u.Input
	t.Output += u.Output
	t.Cached += u.Cached
	t.ReadReported += u.ReadReported
	t.WriteReported += u.WriteReported
	t.Written += u.Written
	t.Priced += u.Priced
	t.Subscription += u.Subscription
	t.Retries += u.Retries
	t.Failed += u.Failed
	t.Cost += u.Cost
}
