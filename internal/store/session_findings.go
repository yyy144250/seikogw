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
	overlaps := e.At < o.busyUntil
	o.busyUntil = max(o.busyUntil, e.At+int64(math.Ceil(e.DurationMS)))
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
	if prev == nil || e == nil || prev.At >= e.At || !sameSessionConditions(prev, e) {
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
	return e.Result() == "success" && e.Known && e.Input > 0 && !metering.UsageConflict(e) &&
		e.At > 0 && e.DurationMS > 0 && e.Attempts == 1 &&
		e.Model != "" && e.Upstream != "" && e.AccountRef != "" && e.Provider != 0 &&
		e.Path != "" && e.Protocol != "" && usageKind(e) != "unknown" &&
		e.Inbound != nil && e.Inbound.Total > 0 && e.Adapted != nil && e.Adapted.Total > 0
}

func sameSessionConditions(a, b *insight.Event) bool {
	if a.Model != b.Model || a.Upstream != b.Upstream || a.Purpose != b.Purpose ||
		a.Provider != b.Provider || a.AccountRef != b.AccountRef || a.SourceKind != b.SourceKind ||
		a.Path != b.Path || a.Protocol != b.Protocol || a.OmittedTools != b.OmittedTools {
		return false
	}
	if a.Wire != nil || b.Wire != nil {
		return a.Wire != nil && b.Wire != nil && a.Wire.Inbound == b.Wire.Inbound && a.Wire.OutputLimit == b.Wire.OutputLimit
	}
	return true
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
