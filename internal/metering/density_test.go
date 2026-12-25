package metering

import (
	"github.com/yyy144250/seikogw/internal/insight"
	"testing"
)

func TestDensityEvidence(t *testing.T) {
	base := insight.Event{Status: 200, StreamEnd: insight.Completed, Audit: &insight.Audit{}, Known: true, Provider: 1, AccountRef: "a", SourceKind: "api", Purpose: "ordinary", Client: "codex", Path: "responses", Protocol: "chat", Upstream: "m", Input: 1200, Adapted: &insight.Shape{Total: 5000}}
	target := base
	target.ID = "target"
	target.At = 10
	target.Input = 3000
	test := func(e, r insight.Event) int {
		var w DensityWindow
		w.Observe(&r, true)
		for range 8 {
			w.Observe(&e, false)
		}
		return w.Alerts()["target"].Samples
	}
	if test(base, target) != 8 {
		t.Fatal("matching history not found")
	}
	for name, change := range map[string]func(*insight.Event){
		"other provider":    func(e *insight.Event) { e.Provider = 2 },
		"other account":     func(e *insight.Event) { e.AccountRef = "b" },
		"missing account":   func(e *insight.Event) { e.AccountRef = "" },
		"other protocol":    func(e *insight.Event) { e.Protocol = "responses" },
		"other purpose":     func(e *insight.Event) { e.Purpose = "suggestion" },
		"other device":      func(e *insight.Event) { e.OriginDevice = "peer" },
		"other size":        func(e *insight.Event) { e.Adapted = &insight.Shape{Total: 6400} },
		"tools":             func(e *insight.Event) { e.Adapted = &insight.Shape{Total: 5000, Tools: 2} },
		"conflicting usage": func(e *insight.Event) { e.Audit = &insight.Audit{Invalid: true} },
		"legacy":            func(e *insight.Event) { e.StreamEnd = "" },
		"missing end":       func(e *insight.Event) { e.StreamEnd = insight.MissingEnd },
		"failure":           func(e *insight.Event) { e.Failure = "bad" },
		"truncated":         func(e *insight.Event) { e.Generation = insight.GenTruncated },
		"canceled":          func(e *insight.Event) { e.StreamEnd = insight.Canceled },
	} {
		a, b := base, target
		change(&a)
		change(&b)
		if test(a, target) > 0 || test(base, b) > 0 {
			t.Error(name)
		}
	}
	target.Input = 1234
	if test(base, target) > 0 {
		t.Fatal("normal request flagged")
	}
}
