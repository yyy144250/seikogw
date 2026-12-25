package metering

import (
	"cmp"
	"slices"

	"github.com/yyy144250/seikogw/internal/insight"
)

// Health counts terminal requests by final destination. Requests is the
// reliability denominator; canceled and generation-limited calls are separate.
type Health struct {
	Diagnostic                                                   string `json:",omitempty"`
	TextSamples, TextFlags                                       int
	Unconfirmed, GenerationLimited, Truncated                    int
	Canceled, Failed, Legacy                                     int
	Requests, Success, Retried, Limited, Measured                int
	NameSamples, NameFlags, UsageSamples, UsageFlags             int
	FirstSamples, SpeedSamples, OutputSamples, CacheSamples      int
	P50, P95, OutputRate, MeanOutput                             float64
	Streams, Interrupted, StreamFailures                         int
	Retries, Fallbacks, Unclassified, EffortSamples, EffortFlags int
	Trend                                                        []Point           `json:",omitempty"`
	Examples                                                     map[string]string `json:",omitempty"`
	first                                                        []latency
	output, ms                                                   float64
	maximum                                                      int64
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
	Accounts          []*AccountHealth `json:",omitempty"`
}
type HealthReport struct {
	Snapshot          int64
	AssessmentWarning string `json:",omitempty"`
	From, Until       int64
	Skipped           int
	Lines             []*Line
}
type RouteKey struct {
	Provider int64
	Model    string
}
type accountKey struct {
	RouteKey
	kind, ref string
}
type HealthWindow struct {
	From, Until int64
	skipped     int
	lines       map[RouteKey]*Line
	accounts    map[accountKey]*AccountHealth
}

func healthEligible(e *insight.Event) bool {
	return !e.RelayOnly && e.Path != "local" && e.Attempts > 0 && e.Status >= 200 && e.Upstream != "" && e.Protocol != ""
}

// Add expects events newest first so Recent stays bounded.
func (w *HealthWindow) Add(e insight.Event) {
	if e.At >= w.Until || e.At < w.From-(w.Until-w.From) {
		return
	}
	if !healthEligible(&e) {
		w.skipped++
		return
	}
	if w.lines == nil {
		w.lines = make(map[RouteKey]*Line)
		w.accounts = make(map[accountKey]*AccountHealth)
	}
	k := RouteKey{e.Provider, e.Upstream}
	l := w.lines[k]
	if l == nil {
		l = &Line{Provider: e.Provider, Model: e.Upstream}
		w.lines[k] = l
	}
	key := accountKey{k, e.SourceKind, e.AccountRef}
	a := w.accounts[key]
	if a == nil {
		a = &AccountHealth{SourceKind: e.SourceKind, AccountRef: e.AccountRef}
		w.accounts[key] = a
		l.Accounts = append(l.Accounts, a)
	}
	h, account := &l.Current, &a.Current
	if e.At < w.From {
		h, account = &l.Previous, &a.Previous
	}
	result := e.Result()
	if result == "canceled" {
		// Preserve the legacy skipped count, and surface the cancellation.
		w.skipped++
	}
	problem := w.observe(h, &e, result)
	w.observe(account, &e, result)
	if problem && h == &l.Current && len(l.Recent) < 5 {
		l.Recent = append(l.Recent, Evidence{e.ID, e.At, e.Status, e.Audit})
	}
}

func (w *HealthWindow) observe(h *Health, e *insight.Event, result string) bool {
	if h.Diagnostic == "" && (e.Incident() != "" || e.Attempts > 1) {
		h.Diagnostic = e.ID
	}
	if result == "canceled" {
		h.Canceled++
		h.remember("canceled", e.ID)
		return false
	}
	if e.GenerationLimited() {
		h.GenerationLimited++
		if e.Generation == insight.GenTruncated {
			h.Truncated++
			h.remember("truncated", e.ID)
		} else {
			h.remember("generation", e.ID)
		}
		return false
	}
	p := w.point(h, e.At)
	if p != nil {
		p.Requests++
		if p.Latest == "" {
			p.Latest = e.ID
		}
	}
	h.Requests++
	if e.StreamRequested == nil && e.StreamEnd == "" {
		h.Legacy++
	}
	h.trace(e)
	switch e.StreamEnd {
	case insight.Completed, insight.StreamFailed, insight.Incomplete, insight.MissingEnd:
		h.Streams++
		if p != nil {
			p.Streams++
		}
		if e.StreamEnd == insight.MissingEnd {
			h.Interrupted++
			h.remember("missing", e.ID)
			if p != nil {
				p.Interrupted++
				if p.MissingID == "" {
					p.MissingID = e.ID
				}
			}
		} else if e.StreamEnd != insight.Completed {
			h.StreamFailures++
			h.remember("protocol", e.ID)
		}
	}
	if e.Status == 429 {
		h.Limited++
		h.remember("limited", e.ID)
	}
	switch result {
	case "unknown":
		h.Unconfirmed++
		h.remember("unknown", e.ID)
		return true
	case "failure":
		h.Failed++
		h.remember("failure", e.ID)
		return true
	}
	h.Success++
	if p != nil {
		p.Success++
	}
	if e.FirstMS > 0 {
		sample := latency{e.FirstMS, e.ID}
		h.first = append(h.first, sample)
		if p != nil {
			p.first = append(p.first, sample)
		}
	}
	h.observeUsage(e)
	problem := false
	if a := e.Audit; a != nil {
		if a.TextTokens >= 1024 {
			h.TextSamples++
			if a.TextGap != nil {
				h.TextFlags++
				h.remember("text", e.ID)
				problem = true
			}
		}
		if a.Reported {
			h.NameSamples++
			if a.Changed || a.Different {
				h.NameFlags++
				h.remember("model", e.ID)
				problem = true
			}
		}
		if e.Known || a.Invalid || a.TotalMismatch {
			h.UsageSamples++
			if a.Invalid || a.TotalMismatch {
				h.UsageFlags++
				h.remember("usage", e.ID)
				problem = true
			}
		}
	}
	return problem
}
func (w *HealthWindow) Report() HealthReport {
	r := HealthReport{From: w.From, Until: w.Until, Skipped: w.skipped, Lines: []*Line{}}
	for _, line := range w.lines {
		line.Current.finish()
		line.Previous.finish()
		for _, account := range line.Accounts {
			account.Current.finish()
			account.Previous.finish()
		}
		slices.SortFunc(line.Accounts, func(a, b *AccountHealth) int {
			return cmp.Or(cmp.Compare(a.SourceKind, b.SourceKind), cmp.Compare(a.AccountRef, b.AccountRef))
		})
		r.Lines = append(r.Lines, line)
	}
	slices.SortFunc(r.Lines, func(a, b *Line) int {
		return cmp.Or(cmp.Compare(a.Model, b.Model), cmp.Compare(a.Provider, b.Provider))
	})
	return r
}
