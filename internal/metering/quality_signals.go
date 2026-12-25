package metering

import "github.com/yyy144250/seikogw/internal/insight"

// ProtocolFallback requires the full sequence of local attempts. One request
// contributes at most one fallback, even when there are multiple retries.
func ProtocolFallback(e *insight.Event) (seen, known bool) {
	w := e.Wire
	if w == nil || w.Truncated || len(w.Attempts) != e.Attempts || e.Attempts == 0 {
		return false, false
	}
	for _, a := range w.Attempts {
		if a.Relay {
			return false, false
		}
		seen = seen || a.Fallback
	}
	return seen, true
}

// QualitySignals reports only observable denominators inside each group.
// A failed response can still contain contradictory counters.
type QualitySignals struct {
	FirstSamples                                                           int
	MeanFirstMS                                                            float64
	Streams, Missing, StreamFailures                                       int
	FallbackSamples, Fallbacks, EffortSamples, EffortFlags                 int
	ToolSamples, Omitted, NameSamples, NameFlags, TokenSamples, TokenFlags int
}

func (s *QualitySignals) observe(e *insight.Event, result string) {
	if result == "success" && e.FirstMS > 0 {
		s.FirstSamples++
		s.MeanFirstMS += (e.FirstMS - s.MeanFirstMS) / float64(s.FirstSamples)
	}
	switch e.StreamEnd {
	case insight.Completed, insight.StreamFailed, insight.Incomplete, insight.MissingEnd:
		s.Streams++
		if e.StreamEnd == insight.MissingEnd {
			s.Missing++
		} else if e.StreamEnd != insight.Completed {
			s.StreamFailures++
		}
	}
	if fallback, known := ProtocolFallback(e); known {
		s.FallbackSamples++
		if fallback {
			s.Fallbacks++
		}
		if r := e.Wire.EffortReport(); !r.Incomplete && e.Wire.Inbound != "unset" {
			s.EffortSamples++
			if r.FirstChange > 0 {
				s.EffortFlags++
			}
		}
	}
	if e.Inbound != nil && e.Inbound.Tools > 0 || e.OmittedTools > 0 {
		s.ToolSamples++
		if e.OmittedTools > 0 {
			s.Omitted++
		}
	}
	if a := e.Audit; a != nil {
		if a.Reported {
			s.NameSamples++
			if a.Changed || a.Different {
				s.NameFlags++
			}
		}
		flag := a.Invalid || a.TotalMismatch || a.TextGap != nil
		if e.Known || flag {
			s.TokenSamples++
		}
		if flag {
			s.TokenFlags++
		}
	}
}
