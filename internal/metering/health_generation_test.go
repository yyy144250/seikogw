package metering

import (
	"testing"

	"github.com/yyy144250/seikogw/internal/insight"
)

func TestHealthSeparatesGenerationLimits(t *testing.T) {
	w := HealthWindow{From: 1, Until: 3}
	for _, gen := range []string{"truncated", "filtered", "refused", "context_limit", "incomplete", "stop", "tools", "failed", "unknown"} {
		w.Add(insight.Event{Provider: 1, Upstream: "m", At: 2, Status: 200, Attempts: 1, Protocol: "chat", StreamEnd: insight.Completed, Generation: gen})
	}
	report := w.Report()
	if len(report.Lines) != 1 {
		t.Fatal(report)
	}
	l := report.Lines[0]
	if h := l.Current; h.GenerationLimited != 5 || h.Requests != 4 || h.Success != 2 || h.Unconfirmed != 1 || len(l.Recent) != 2 {
		t.Fatal(h, l.Recent)
	}
}
