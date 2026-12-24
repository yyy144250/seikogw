package metering

import (
	"testing"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/trace"
)

func TestQualityLimitsEvidenceToObservableAttempts(t *testing.T) {
	w := HealthWindow{From: 1, Until: 3}
	for _, x := range []struct {
		count int
		wire  *trace.Trace
	}{
		{2, nil},
		{2, &trace.Trace{Inbound: "high", Attempts: []trace.Attempt{{Status: 200, Effort: "medium"}}}},
		{2, &trace.Trace{Inbound: "high", Truncated: true, Attempts: []trace.Attempt{{Status: 405, Effort: "medium"}, {Status: 200, Effort: "unset", Fallback: true}}}},
		{1, &trace.Trace{Inbound: "high", Attempts: []trace.Attempt{{Status: 200, Effort: "other"}}}},
		{1, &trace.Trace{Inbound: "unset", Attempts: []trace.Attempt{{Status: 200, Effort: "medium"}}}},
		{1, &trace.Trace{Inbound: "high", Attempts: []trace.Attempt{{Status: 0, Effort: "medium"}}}},
		{1, &trace.Trace{Inbound: "high", Attempts: []trace.Attempt{{Relay: true, Status: 200, Effort: "medium"}}}},
	} {
		w.Add(insight.Event{At: 2, Status: 200, Attempts: x.count, Wire: x.wire, Protocol: "chat", Provider: 1, Upstream: "m"})
	}
	h := w.Report().Lines[0].Current
	if h.EffortSamples != 0 || h.EffortFlags != 0 || h.Unclassified != 3 || h.Fallbacks != 0 || h.Retries != 0 || h.Legacy != 7 || h.Measured != 0 || h.SpeedSamples != 0 {
		t.Fatalf("%+v", h)
	}
}
