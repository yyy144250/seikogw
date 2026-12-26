package agentdata

import (
	"github.com/yyy144250/seikogw/internal/requestshape"
	"github.com/yyy144250/seikogw/internal/store"
)

// ContextAdvice deliberately omits the carrier index, request position and
// all local identifiers. Hits counts repeats, jumps or prominent requests.
type ContextAdvice struct {
	Kind          string `json:"kind"`
	Target        string `json:"target"`
	Action        string `json:"suggested_action"`
	Hits          int    `json:"hits"`
	RepeatedBytes int64  `json:"repeated_result_bytes,omitempty"`
	Partial       bool   `json:"partial,omitempty"`
	Delta         int    `json:"delta_json_bytes,omitempty"`
	Trend         string `json:"trend,omitempty"`
	Followups     *int   `json:"followups,omitempty"`
}

// Keep the action vocabulary shared with input growth suggestions.
func contextAction(target string) string {
	switch target {
	case "instructions":
		return "avoid_repeating_instructions"
	case "tools":
		return "load_tools_on_demand"
	case "messages":
		return "summarize_history"
	case "results":
		return "limit_tool_output"
	case "total":
		return "narrow_context"
	}
	return ""
}

func contextAdvice(r store.ContextReport) []ContextAdvice {
	var out []ContextAdvice
	for _, tip := range r.Coach {
		a := ContextAdvice{Kind: tip.Kind, Target: tip.Target, Action: contextAction(tip.Target)}
		if a.Action == "" {
			continue
		}
		switch tip.Kind {
		case "carry":
			if tip.Target != "results" || tip.Carrier < 0 || tip.Carrier >= len(r.Repeated) {
				continue
			}
			c := r.Repeated[tip.Carrier]
			if c.Repeats <= 0 || c.RepeatedBytes <= 0 {
				continue
			}
			a.Hits, a.RepeatedBytes, a.Partial = c.Repeats, c.RepeatedBytes, r.Partial
		case "recurring":
			p := r.Pattern
			if r.Measured <= r.Legacy || p == nil || p.Hits <= 0 || p.Part != tip.Target || tip.Target == "total" {
				continue
			}
			a.Hits = p.Hits
		case "spike":
			s := r.Growth.Spike
			if r.Measured <= r.Legacy || s == nil || r.Growth.Spikes <= 0 || s.Delta <= 0 {
				continue
			}
			switch s.State {
			case requestshape.SpikeSustained:
			case requestshape.SpikeReverted:
				a.Action = "check_one_off_input"
			case requestshape.SpikeUncertain:
				a.Action = "observe_next_requests"
				if s.Index+s.Followups < r.Requests {
					a.Action = "check_measurement_gap"
				}
			default:
				continue
			}
			a.Hits, a.Delta, a.Trend, a.Followups = r.Growth.Spikes, s.Delta, s.State, new(s.Followups)
		default:
			continue
		}
		out = append(out, a)
	}
	return out
}
