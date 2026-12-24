package metering

import (
	"cmp"
	"math"
	"slices"

	"github.com/yyy144250/seikogw/internal/insight"
)

// AccountHealth uses the source slot of the final target. An empty slot is
// kept separately, never assigned to an account from today's configuration.
type AccountHealth struct {
	SourceKind, AccountRef string
	Current, Previous      Health
}

// Point is one fixed-duration slice of the current window. Zero samples are a
// gap: neither a 0% completion rate nor a 0 ms latency.
type Point struct {
	From, Until                                           int64
	Requests, Success, Streams, Interrupted, FirstSamples int
	P95                                                   float64
	P95ID, Latest, MissingID                              string
	first                                                 []latency
}

type latency struct {
	ms float64
	id string
}

func percentiles(samples []latency) (p50 float64, p95 latency) {
	if len(samples) == 0 {
		return 0, latency{}
	}
	slices.SortStableFunc(samples, func(a, b latency) int { return cmp.Compare(a.ms, b.ms) })
	return samples[(len(samples)-1)/2].ms, samples[int(math.Ceil(float64(len(samples))*.95))-1]
}

func (w *HealthWindow) point(h *Health, at int64) *Point {
	if at < w.From {
		return nil // Only the current period has a chart.
	}
	length := w.Until - w.From
	if h.Trend == nil {
		// 24 hours → six 4h slices, 7 days → daily, 30 days → ten 3d slices.
		n := 6
		switch length {
		case 7 * 86400000:
			n = 7
		case 30 * 86400000:
			n = 10
		}
		n = min(n, int(length))
		h.Trend = make([]Point, n)
		for i := range h.Trend {
			h.Trend[i].From = w.From + int64(i)*length/int64(n)
			h.Trend[i].Until = w.From + int64(i+1)*length/int64(n)
		}
	}
	for i := range h.Trend {
		if at < h.Trend[i].Until {
			return &h.Trend[i]
		}
	}
	return nil
}

// One request reference per signal bounds the bridge payload. Look up the
// actual event by ID only when the user opens it.
func (h *Health) remember(kind, id string) {
	if id == "" {
		return
	}
	if h.Examples == nil {
		h.Examples = make(map[string]string)
	}
	if h.Examples[kind] == "" {
		h.Examples[kind] = id
	}
}

func (h *Health) trace(e *insight.Event) {
	if e.Attempts > 1 {
		h.Retried++
	}
	wire := e.Wire
	if wire == nil || wire.Truncated || len(wire.Attempts) != e.Attempts {
		h.Unclassified += max(0, e.Attempts-1)
		return
	}
	for _, a := range wire.Attempts[1:] {
		if a.Fallback {
			h.Fallbacks++
			h.remember("fallback", e.ID)
		} else {
			h.Retries++
			h.remember("retry", e.ID)
		}
	}
	if r := wire.EffortReport(); !r.Incomplete && wire.Inbound != "unset" {
		h.EffortSamples++
		if r.FirstChange != 0 {
			h.EffortFlags++
			h.remember("effort", e.ID)
		}
	}
}

func (h *Health) observeUsage(e *insight.Event) {
	if !e.Known {
		h.remember("unmeasured", e.ID)
		return
	}
	h.Measured++
	if e.CacheReported || e.Cached > 0 {
		h.CacheSamples++
	} else {
		h.remember("uncached", e.ID)
	}
	if e.Output < 0 || e.Audit != nil && (e.Audit.Invalid || e.Audit.TotalMismatch) {
		return
	}
	h.OutputSamples++
	h.MeanOutput += (float64(e.Output) - h.MeanOutput) / float64(h.OutputSamples)
	if e.DurationMS > 0 {
		h.SpeedSamples++
		h.output += float64(e.Output)
		h.ms += e.DurationMS
	}
	// Keep an example to help explain a cross-provider usage difference.
	if h.OutputSamples == 1 || e.Output > h.maximum {
		h.maximum = e.Output
		delete(h.Examples, "output")
		h.remember("output", e.ID)
	}
}

func (h *Health) finish() {
	h.FirstSamples = len(h.first)
	p50, p95 := percentiles(h.first)
	h.P50, h.P95 = p50, p95.ms
	h.remember("p95", p95.id)
	if h.ms > 0 {
		h.OutputRate = h.output * 1000 / h.ms
	}
	for i := range h.Trend {
		p := &h.Trend[i]
		p.FirstSamples = len(p.first)
		_, sample := percentiles(p.first)
		p.P95, p.P95ID = sample.ms, sample.id
	}
}
