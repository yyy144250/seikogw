package metering

import (
	"cmp"
	"math"
	"slices"

	"github.com/yyy144250/seikogw/internal/insight"
)

// Health counts terminal requests, not every attempt of a retried request.
type Health struct {
	TextSamples, TextFlags                           int
	Unconfirmed, GenerationLimited                   int
	Requests, Success, Retried, Limited, Measured    int
	NameSamples, NameFlags, UsageSamples, UsageFlags int
	FirstSamples                                     int
	P50, P95                                         float64
	first                                            []float64
}
type Evidence struct {
	ID     string
	At     int64
	Status int
	Audit  *insight.Audit
}
type Assessment struct {
	At, MS      int64
	Version     int
	Kind, State string
}
type Line struct {
	Checks            []Assessment `json:",omitempty"`
	Provider          int64
	Model             string
	Current, Previous Health
	Recent            []Evidence
}
type HealthReport struct {
	AssessmentWarning string `json:",omitempty"`
	From, Until       int64
	Skipped           int
	Lines             []*Line
}
type RouteKey struct {
	Provider int64
	Model    string
}
type HealthWindow struct {
	From, Until int64
	skipped     int
	lines       map[RouteKey]*Line
}

// Add expects events newest first so Recent stays bounded.
func (w *HealthWindow) Add(e insight.Event) {
	if e.At >= w.Until || e.At < w.From-(w.Until-w.From) {
		return
	}
	if e.RelayOnly || e.Path == "local" || e.Attempts <= 0 || e.Result() == "canceled" || e.Status < 200 || e.Upstream == "" || e.Protocol == "" {
		w.skipped++
		return
	}
	if w.lines == nil {
		w.lines = make(map[RouteKey]*Line)
	}
	k := RouteKey{e.Provider, e.Upstream}
	l := w.lines[k]
	if l == nil {
		l = &Line{Provider: e.Provider, Model: e.Upstream}
		w.lines[k] = l
	}
	h := &l.Current
	if e.At < w.From {
		h = &l.Previous
	}
	if e.GenerationLimited() {
		h.GenerationLimited++
		return
	}
	h.Requests++
	if e.Attempts > 1 {
		h.Retried++
	}
	problem := e.Result() != "success"
	if e.Result() == "unknown" {
		h.Unconfirmed++
	}
	if e.Status == 429 {
		h.Limited++
	}
	if !problem {
		h.Success++
		if e.FirstMS > 0 {
			h.first = append(h.first, e.FirstMS)
		}
		if e.Known {
			h.Measured++
		}
		if a := e.Audit; a != nil {
			if a.TextTokens >= 1024 {
				h.TextSamples++
				if a.TextGap != nil {
					h.TextFlags++
					problem = true
				}
			}
			if a.Reported {
				h.NameSamples++
				if a.Changed || a.Different {
					h.NameFlags++
					problem = true
				}
			}
			if e.Known || a.Invalid || a.TotalMismatch {
				h.UsageSamples++
				if a.Invalid || a.TotalMismatch {
					h.UsageFlags++
					problem = true
				}
			}
		}
	}
	if problem && h == &l.Current && len(l.Recent) < 5 {
		l.Recent = append(l.Recent, Evidence{e.ID, e.At, e.Status, e.Audit})
	}
}
func (h *Health) finish() {
	if len(h.first) == 0 {
		return
	}
	slices.Sort(h.first)
	h.FirstSamples = len(h.first)
	h.P50 = h.first[(h.FirstSamples-1)/2]
	h.P95 = h.first[int(math.Ceil(float64(h.FirstSamples)*.95))-1]
}
func (w *HealthWindow) Report() HealthReport {
	r := HealthReport{From: w.From, Until: w.Until, Skipped: w.skipped, Lines: []*Line{}}
	for _, line := range w.lines {
		line.Current.finish()
		line.Previous.finish()
		r.Lines = append(r.Lines, line)
	}
	slices.SortFunc(r.Lines, func(a, b *Line) int {
		return cmp.Or(cmp.Compare(a.Model, b.Model), cmp.Compare(a.Provider, b.Provider))
	})
	return r
}
