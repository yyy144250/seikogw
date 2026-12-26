package store

import "github.com/yyy144250/seikogw/internal/requestshape"

// ContextAdvice points back to the evidence in the same report. Carrier is
// a zero-based index into Repeated, only meaningful for kind "carry". No
// request body or computed savings are needed to recommend a next step.
type ContextAdvice struct {
	Kind, Target string
	Carrier      int
}

// Sort by actionable evidence, not by an estimate of cost. Each kind has
// at most one example. The daily and whole-session views use their own
// scope, so never use an index in one report to address another.
func contextAdvice(r ContextReport) []ContextAdvice {
	var out []ContextAdvice
	for i, t := range r.Repeated {
		if t.Repeats >= 3 && t.Bytes >= 4<<10 || t.Repeats >= 2 && t.RepeatedBytes >= 32<<10 {
			out = append(out, ContextAdvice{Kind: "carry", Target: "results", Carrier: i})
			break
		}
	}
	s := r.Growth.Spike
	spike := func() {
		target := s.Part
		if target == "" || target == "other" {
			target = "total"
		}
		out = append(out, ContextAdvice{Kind: "spike", Target: target})
	}
	if s != nil && s.State == requestshape.SpikeSustained {
		spike()
	}
	if p := r.Pattern; p != nil {
		out = append(out, ContextAdvice{Kind: "recurring", Target: p.Part})
	}
	if s != nil && s.State != requestshape.SpikeSustained {
		spike()
	}
	return out
}
