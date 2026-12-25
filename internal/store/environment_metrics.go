package store

import (
	"errors"
	"time"

	"github.com/yyy144250/seikogw/internal/doctor"
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
)

// EnvironmentWindow counts fallbacks at ingress, then restricts other metrics
// to requests with the same observed destination and protocol as the anchor.
// Keep the input denominator for cache reporting separate from all known input.
type EnvironmentWindow struct {
	From, Until                                             int64
	Data                                                    *metering.Variant
	TotalMS                                                 float64
	Timed                                                   int
	CacheInput, CacheRead                                   int64
	EntryRequests, FallbackSamples, FallbackCalls, Attempts int
}
type EnvironmentMetrics struct {
	Base, Selected EnvironmentWindow
	Notes          []string
}
type cohort struct {
	anchor   insight.Event
	config   metering.ObservedConfig
	window   EnvironmentWindow
	variants metering.Variants
}

func newCohort(anchor insight.Event, span int64) *cohort {
	return &cohort{anchor: anchor, config: metering.ObserveConfig(&anchor), window: EnvironmentWindow{From: anchor.At + 1 - span, Until: anchor.At + 1}}
}

// Exclude all outbound and derived fields here. Matching on final protocol
// or fallback status would force the fallback rate toward 0% or 100%.
func sameEntry(a, b metering.ObservedConfig) bool {
	return a.Client == b.Client && a.Launcher == b.Launcher && a.Expected == b.Expected &&
		a.Entry == b.Entry && a.Path == b.Path && a.Stream == b.Stream && a.Inbound == b.Inbound &&
		a.Limit == b.Limit && a.ConfiguredWindow == b.ConfiguredWindow
}

func (c *cohort) add(e *insight.Event) {
	w := &c.window
	if e.At < w.From || e.At >= w.Until || e.OriginDevice != c.anchor.OriginDevice || e.Purpose != c.anchor.Purpose || e.CodexBuiltin != c.anchor.CodexBuiltin {
		return
	}
	cfg := metering.ObserveConfig(e)
	if !sameEntry(cfg, c.config) {
		return
	}
	w.EntryRequests++
	if fallback, known := doctor.ProtocolFallback(e); known {
		w.FallbackSamples++
		if fallback {
			w.FallbackCalls++
		}
	}
	if cfg != c.config {
		return
	}
	c.variants.Add(e)
	if e.Result() != "canceled" && e.DurationMS > 0 {
		w.Timed++
		w.TotalMS += e.DurationMS
	}
	if e.Known && (e.CacheReported || e.Cached > 0) && e.Cached >= 0 && e.Cached <= e.Input {
		w.CacheInput += e.Input
		w.CacheRead += e.Cached
	}
	w.Attempts += e.Attempts
}
func (c *cohort) report() EnvironmentWindow {
	if options := c.variants.Report("", "").Options; len(options) > 0 {
		c.window.Data = options[0]
	}
	return c.window
}

// Equal, disjoint windows end at each anchor's request start, inclusive.
// Both windows are read from the same SQLite snapshot, only on explicit demand.
func (s *Store) BaselineMetrics(id int64, request, other string) (EnvironmentMetrics, error) {
	var out EnvironmentMetrics
	a, b, err := s.environmentPair(id, request, other)
	if err != nil {
		return out, err
	}
	if other == "" || b.At == a.At || a.At <= 0 || b.At <= 0 {
		return out, errors.New("请选择时间不同的两次调用")
	}
	span := min(int64(24*time.Hour/time.Millisecond), max(a.At, b.At)-min(a.At, b.At), a.At, b.At)
	left, right := newCohort(a, span), newCohort(b, span)
	first, second := left, right
	if a.At > b.At {
		first, second = right, left
	}
	err = s.walkPeriods(Scope{From: second.window.From, Until: second.window.Until}, 1<<62, first.window.From, first.window.Until, func(e *insight.Event) { first.add(e); second.add(e) })
	if err != nil {
		return out, err
	}
	out.Base, out.Selected = left.report(), right.report()
	x, y := out.Base.Data, out.Selected.Data
	if x == nil || y == nil {
		return EnvironmentMetrics{}, errors.New("样本已不可用")
	}
	note := func(s string) { out.Notes = append(out.Notes, s) }
	if x.Key != y.Key || a.OriginDevice != b.OriginDevice || a.Purpose != b.Purpose || a.CodexBuiltin != b.CodexBuiltin {
		note("配置、设备或用途存在差异。")
	}
	if x.Partial || y.Partial || a.Purpose == "" || a.Purpose == "unknown" || b.Purpose == "" || b.Purpose == "unknown" {
		note("账号、协议或用途等证据不完整。")
	}
	if x.Requests < 10 || y.Requests < 10 {
		note("至少一侧不足 10 次，仅作样本展示。")
	}
	if x.FirstSamples < 20 || y.FirstSamples < 20 {
		note("首段样本不足 20 的一侧不展示 P95。")
	}
	if x.Known < x.Requests || y.Known < y.Requests {
		note("计量未覆盖全部请求。")
	}
	return out, nil
}
