package store

import (
	"math"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
)

// IDs are local links into the reviewed snapshot. Counts use a separate
// denominator per observation, never the length of the displayed timeline.
type SessionFinding struct {
	Part                  string
	DeltaBytes            int
	Kind, ID, PreviousID  string
	Hits, Samples         int64
	Before, After         int64
	BeforeRate, AfterRate float64
}

type sessionObservations struct {
	failed, auxiliary, growth, drop SessionFinding
	previous, pending               *insight.Event
	busyUntil                       int64
}

func (f *SessionFinding) example(e *insight.Event) {
	f.Hits++
	if n := e.Input + e.Output; f.ID == "" || n > f.After {
		f.ID = e.ID
		f.After = n
	}
}

func (o *sessionObservations) add(e *insight.Event) {
	if e.Result() == "failure" {
		o.failed.Samples++
		if e.Known {
			o.failed.example(e)
		}
	}
	o.auxiliary.Samples++
	// Do not infer background work from an endpoint name, model or timing.
	switch usageKind(e) {
	case "title", "description", "suggestion", "safety", "approval", "compact", "memory":
		o.auxiliary.example(e)
	}

	// A later start can reveal concurrent work during the second sample.
	// Keep one pending pair until that start is known, or the snapshot ends.
	// Starts have only millisecond precision. A start in the last
	// observed millisecond cannot establish that the prior call ended.
	overlaps := e.At <= o.busyUntil
	o.busyUntil = max(o.busyUntil, e.At+int64(max(0, e.DurationMS)))
	if overlaps {
		o.previous, o.pending = nil, nil
		return
	}
	o.compare()
	o.previous, o.pending = o.pending, nil
	if pairEvidence(e) {
		o.pending = e
	}
}

func (o *sessionObservations) compare() {
	prev, e := o.previous, o.pending
	if prev == nil || e == nil || prev.ID == e.ID || prev.At >= e.At || !sameSessionConditions(prev, e) {
		return
	}
	g := &o.growth
	g.Samples++
	if delta := e.Input - prev.Input; delta >= 1024 && delta >= prev.Input {
		g.Hits++
		if g.ID == "" || delta > g.After-g.Before {
			g.ID, g.PreviousID = e.ID, prev.ID
			g.Before, g.After = prev.Input, e.Input
			g.contextChange(prev.Inbound, e.Inbound, false)
		}
	}
	// Restrict cache comparisons to substantial requests of similar size.
	if !metering.CacheReported(prev) || !metering.CacheReported(e) || min(prev.Input, e.Input) < 1000 ||
		math.Abs(float64(e.Input-prev.Input)) > 0.2*float64(prev.Input) {
		return
	}
	d := &o.drop
	d.Samples++
	before, after := float64(prev.Cached)/float64(prev.Input), float64(e.Cached)/float64(e.Input)
	if before-after >= 0.25 && e.Cached < prev.Cached {
		d.Hits++
		if d.ID == "" || before-after > d.BeforeRate-d.AfterRate {
			d.ID, d.PreviousID = e.ID, prev.ID
			d.Before, d.After = prev.Cached, e.Cached
			d.BeforeRate, d.AfterRate = before, after
			d.contextChange(prev.Inbound, e.Inbound, true)
		}
	}
}

func pairEvidence(e *insight.Event) bool {
	return e.AccountRef != "" && pairContextEvidence(e)
}

// Input size can still be observed without knowing which subscription
// account was used. Cache and account comparisons require pairEvidence.
func pairContextEvidence(e *insight.Event) bool {
	if e.ID == "" || e.RelayOnly || e.Path == "local" || e.Result() != "success" ||
		!e.Known || e.Input <= 0 || metering.UsageConflict(e) ||
		e.At <= 0 || e.DurationMS <= 0 || e.Attempts != 1 ||
		e.Client == "" || e.SourceKind == "" || e.Model == "" || e.Upstream == "" ||
		e.Provider == 0 || e.Path == "" || e.Protocol == "" ||
		usageKind(e) == "unknown" || e.Inbound == nil || e.Inbound.Total <= 0 ||
		e.Adapted == nil || e.Adapted.Total <= 0 {
		return false
	}
	if a := e.Audit; a != nil && (a.Changed || a.Different || a.TextGap != nil) {
		return false
	}
	// Legacy events may predate wire capture. A recorded but incomplete
	// attempt, however, cannot establish the actual protocol or effort.
	w := e.Wire
	if w == nil {
		return true
	}
	if len(w.Attempts) != 1 || w.EffortReport().Incomplete || w.OutputLimit == "unknown" {
		return false
	}
	a := w.Attempts[0]
	return !a.Fallback && a.Protocol == e.Protocol && a.Status == e.Status
}

func sameSessionConditions(a, b *insight.Event) bool {
	// Compare observed values, including absent fields. The configuration
	// projection covers both requested and final outbound effort.
	return a.Inbound.Version == b.Inbound.Version &&
		a.SameEntry(b) && a.PurposeSource == b.PurposeSource &&
		a.OmittedTools == b.OmittedTools && a.StreamEnd == b.StreamEnd &&
		(a.Wire == nil) == (b.Wire == nil) && metering.ObserveConfig(a) == metering.ObserveConfig(b)
}

func (o *sessionObservations) report() []SessionFinding {
	o.compare()
	o.previous, o.pending = nil, nil
	o.failed.Kind = "failed_usage"
	o.auxiliary.Kind = "auxiliary"
	o.growth.Kind = "input_growth"
	o.drop.Kind = "cache_drop"
	out := make([]SessionFinding, 0, 3)
	for _, f := range []SessionFinding{o.failed, o.growth, o.drop, o.auxiliary} {
		if f.Hits > 0 && len(out) < 3 {
			out = append(out, f)
		}
	}
	return out
}

// contextChange points to a single, measurable part of the incoming JSON.
// Cache comparisons consider decreases too. Equal lengths cannot establish
// that content or cache keys stayed the same.
func (f *SessionFinding) contextChange(a, b *insight.Shape, both bool) {
	f.Part, f.DeltaBytes = "", 0
	largest := 0
	for _, v := range []struct {
		k     string
		delta int
	}{
		{"instructions", b.Instructions - a.Instructions},
		{"tools", b.Tools - a.Tools},
		{"messages", b.Messages - a.Messages},
		{"results", b.Results - a.Results},
		{"other", b.Other - a.Other},
	} {
		size := v.delta
		if both && size < 0 {
			size = -size
		}
		if size <= 0 || size < largest {
			continue
		}
		if size == largest || v.k == "other" {
			f.Part, f.DeltaBytes = "", 0
		} else {
			f.Part, f.DeltaBytes = v.k, v.delta
		}
		largest = size
	}
}
