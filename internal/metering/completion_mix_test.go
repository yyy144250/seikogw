package metering

import (
	"fmt"
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/trace"
	"math"
	"testing"
)

func TestCompletionMix(t *testing.T) {
	review := func(oldOrdinary, newOrdinary, total, fail int) QualityReview {
		w := QualityWindow{Query: QualityQuery{From: 1000, Until: 2000, Provider: 1, Model: "actual"}}
		stream := true
		for _, period := range []int{1, 0} {
			ordinary := []int{oldOrdinary, newOrdinary}[period]
			for i := total - 1; i >= 0; i-- {
				e := insight.Event{ID: fmt.Sprint(period, "-", i), At: int64(period*1000 + i), Client: "codex", AccountRef: "a", SourceKind: "api", Provider: 1,
					Model: "legal-alias", Upstream: "actual", Path: "responses", Protocol: "responses", StreamRequested: &stream, StreamEnd: insight.Completed,
					Purpose: "ordinary", Status: 200, Attempts: 1, Audit: &insight.Audit{Reported: true}, Wire: &trace.Trace{Inbound: "high", OutputLimit: "unset"}}
				if i >= ordinary {
					e.Purpose = "suggestion"
					if (i-ordinary)%2 == 0 {
						e.Status = 429
					}
				}
				if i < fail && period == 1 {
					e.Status = 401
				}
				w.Add(&e)
			}
		}
		return w.Report()
	}
	mix := review(80, 20, 100, 0)
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-10 }
	if mix.Verdict != "mix" || mix.Previous.Success != 90 || mix.Current.Success != 60 || mix.Previous.Matched != 100 || mix.Current.Matched != 100 ||
		!near(mix.MixChange, -.3) || !near(mix.RateChange, 0) || !near(mix.Previous.Adjusted, .75) || !near(mix.Current.Adjusted, .75) {
		t.Fatal(mix)
	}
	for _, g := range mix.Groups {
		if !near(g.Weight, .5) || g.Current.Signals.NameFlags != 0 || g.Current.Signals.NameSamples != g.Current.Requests {
			t.Fatal(g)
		}
	}
	for _, tc := range []struct {
		oldN, newN, total, fail int
		verdict                 string
	}{
		{80, 80, 100, 10, "decline"}, {100, 0, 100, 0, "no_overlap"}, {10, 10, 10, 5, "insufficient"},
		{96, 96, 100, 20, "insufficient"}, {80, 80, 100, 0, "stable"}, {80, 20, 100, 5, "mixed"},
		{100, 70, 100, 20, "insufficient"},
	} {
		r := review(tc.oldN, tc.newN, tc.total, tc.fail)
		if r.Verdict != tc.verdict {
			t.Fatalf("%+v: %+v", tc, r)
		}
		a, b := r.Previous, r.Current
		if r.Common > 0 && !near(r.RateChange+r.MixChange, float64(b.MatchedSuccess)/float64(b.Matched)-float64(a.MatchedSuccess)/float64(a.Matched)) {
			t.Fatalf("unbalanced %+v", r)
		}
	}
}

func TestQualitySignalsKeepFailedUsageAndUnknownSamples(t *testing.T) {
	var s QualitySignals
	e := insight.Event{Status: 200, StreamEnd: insight.MissingEnd, FirstMS: 1200, Attempts: 2, Audit: &insight.Audit{Invalid: true}, OmittedTools: 1,
		Wire: &trace.Trace{Inbound: "high", Attempts: []trace.Attempt{{Status: 405, Effort: "high"}, {Status: 200, Effort: "unset", Fallback: true}}}}
	s.observe(&e, e.Result())
	e.Wire.Truncated = true
	e.StreamEnd = insight.Completed
	e.OmittedTools = 0
	e.Audit = nil
	e.FirstMS = 80
	s.observe(&e, e.Result())
	if s.TokenSamples != 1 || s.TokenFlags != 1 || s.Streams != 2 || s.Missing != 1 || s.FirstSamples != 1 || s.MeanFirstMS != 80 || s.FallbackSamples != 1 || s.Fallbacks != 1 || s.EffortSamples != 1 || s.EffortFlags != 1 || s.ToolSamples != 1 || s.Omitted != 1 {
		t.Fatal(s)
	}
}
