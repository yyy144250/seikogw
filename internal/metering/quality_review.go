package metering

import (
	"cmp"
	"slices"

	"github.com/yyy144250/seikogw/internal/insight"
)

// QualityQuery pins the same destination, clock and append boundary as the
// selected health line. An empty recorded account can be selected explicitly.
type QualityQuery struct {
	From, Until, Snapshot, Provider int64
	Model, SourceKind, AccountRef   string
	SingleAccount                   bool
}

type QualityPeriod struct {
	Adjusted                                   float64
	Requests, Success, Matched, MatchedSuccess int
	Excluded, Unknown, Unverified, Unmatched   int
	Sample                                     string
}

type QualityReview struct {
	Verdict               string
	RateChange, MixChange float64
	Previous, Current     QualityPeriod
	Common, Total         int
	Groups                []*QualityGroup
	Samples               []string
	Overflow              bool
}

// EntryConditions deliberately excludes observed outcomes, attempt counts,
// final protocol, fallback, final effort and tool omissions.
type EntryConditions struct {
	Client, Entry, Path, Purpose, Device, Stream, Inbound, Limit string
	Source, Account, Launcher, Expected                          string
	Builtin                                                      bool
	Window                                                       int
}

type QualityGroup struct {
	Weight float64
	EntryConditions
	Current, Previous GroupCounts
}

type GroupCounts struct {
	Signals           QualitySignals
	Requests, Success int
	Sample            string
	flagged           bool
}

type QualityWindow struct {
	Query  QualityQuery
	report QualityReview
	groups map[EntryConditions]*QualityGroup
}

func conditions(e *insight.Event) (EntryConditions, bool) {
	c := ObserveConfig(e)
	for _, v := range []string{c.Client, c.Entry, c.Path, c.Stream, c.Inbound, c.Limit, c.Source, e.Purpose} {
		if v == "" || v == "unknown" || v == "other" {
			return EntryConditions{}, false
		}
	}
	// A native subscription reports the entrance, but supplies no account.
	if c.Account == "" && !(e.Client == "codex-login" && c.Source == "subscription") {
		return EntryConditions{}, false
	}
	return EntryConditions{Client: c.Client, Entry: c.Entry, Path: c.Path, Purpose: e.Purpose, Device: e.OriginDevice,
		Stream: c.Stream, Inbound: c.Inbound, Limit: c.Limit, Source: c.Source, Account: c.Account, Launcher: c.Launcher,
		Expected: c.Expected, Builtin: e.CodexBuiltin, Window: c.ConfiguredWindow}, true
}

// Add accepts rows newest first. One observation represents a client call,
// including when a 405 or 501 was followed by a successful adaptation.
func (w *QualityWindow) Add(e *insight.Event) {
	q := w.Query
	if e.At < q.From-(q.Until-q.From) || e.At >= q.Until || e.Provider != q.Provider || e.Upstream != q.Model || !healthEligible(e) {
		return
	}
	if (q.SingleAccount || q.SourceKind != "" || q.AccountRef != "") && (e.SourceKind != q.SourceKind || e.AccountRef != q.AccountRef) {
		return
	}
	p := &w.report.Current
	previous := e.At < q.From
	if previous {
		p = &w.report.Previous
	}
	result := e.Result()
	if result == "canceled" || e.GenerationLimited() {
		p.Excluded++
		return
	}
	p.Requests++
	if result == "success" {
		p.Success++
	}
	if p.Sample == "" {
		p.Sample = e.ID
	}
	if e.AccountRef == "" {
		p.Unverified++
	}
	k, ok := conditions(e)
	if !ok || e.StreamEnd == "" {
		p.Unknown++
		return
	}
	if w.groups == nil {
		w.groups = make(map[EntryConditions]*QualityGroup)
	}
	g := w.groups[k]
	if g == nil {
		// Prevent a stream of unique client choices from growing memory indefinitely.
		if len(w.groups) >= 4096 {
			w.report.Overflow = true
			return
		}
		g = &QualityGroup{EntryConditions: k}
		w.groups[k] = g
	}
	n := &g.Current
	if previous {
		n = &g.Previous
	}
	n.Signals.observe(e, result)
	n.Requests++
	if result == "success" {
		n.Success++
	}
	if !n.flagged {
		flagged := e.Incident() != "" || e.Attempts > 1
		if n.Sample == "" || flagged {
			n.Sample = e.ID
			n.flagged = flagged
		}
	}
}

func (w *QualityWindow) Report() QualityReview {
	r := w.report
	r.Total = len(w.groups)
	r.Groups = make([]*QualityGroup, 0, r.Total)
	for _, g := range w.groups {
		if g.Current.Requests > 0 && g.Previous.Requests > 0 {
			r.Common++
			r.Current.Matched += g.Current.Requests
			r.Current.MatchedSuccess += g.Current.Success
			r.Previous.Matched += g.Previous.Requests
			r.Previous.MatchedSuccess += g.Previous.Success
		}
		r.Groups = append(r.Groups, g)
	}
	r.Current.Unmatched = r.Current.Requests - r.Current.Matched - r.Current.Unknown
	r.Previous.Unmatched = r.Previous.Requests - r.Previous.Matched - r.Previous.Unknown
	slices.SortFunc(r.Groups, func(a, b *QualityGroup) int {
		return cmp.Or(
			cmp.Compare(min(b.Current.Requests, b.Previous.Requests), min(a.Current.Requests, a.Previous.Requests)),
			cmp.Compare(b.Current.Requests+b.Previous.Requests, a.Current.Requests+a.Previous.Requests),
			cmp.Compare(a.Current.Sample, b.Current.Sample), cmp.Compare(a.Previous.Sample, b.Previous.Sample))
	})
	r.decompose()
	add := func(id string) {
		if id != "" && len(r.Samples) < 12 && !slices.Contains(r.Samples, id) {
			r.Samples = append(r.Samples, id)
		}
	}
	for _, g := range r.Groups {
		if g.Current.flagged {
			add(g.Current.Sample)
			add(g.Previous.Sample)
		}
	}
	for _, g := range r.Groups {
		add(g.Current.Sample)
		add(g.Previous.Sample)
	}
	add(r.Current.Sample)
	add(r.Previous.Sample)
	r.Groups = r.Groups[:min(50, len(r.Groups))]
	return r
}
