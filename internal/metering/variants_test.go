package metering

import (
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/trace"
	"testing"
)

func TestVariantEvidence(t *testing.T) {
	var v Variants
	for i := range 21 {
		effort := "high"
		if i == 20 {
			effort = "medium"
		}
		v.Add(&insight.Event{Client: "cli", Model: "g", Upstream: "m", At: int64(50 - i), FirstMS: float64(i + 1), Status: 200, Generation: "stop", Protocol: "p", AccountRef: "a", Provider: 1, SourceKind: "api", Attempts: 1, Wire: &trace.Trace{Inbound: effort, OutputLimit: "unset", Attempts: []trace.Attempt{{Effort: effort}}}})
	}
	r := v.Report("", "")
	if r.Total != 2 || r.Options[0].P95 != 19 || r.Options[0].P50 != 10 || r.Options[0].MeanFirst != 10.5 || r.Options[0].Normal != 20 || r.Right != r.Options[0].Key || r.Left != r.Options[1].Key || len(r.Notes) < 3 {
		t.Fatal(r)
	}
	if !differentMix(map[string]int{"a": 1}, map[string]int{"b": 1}) {
		t.Fatal("mix")
	}
}
