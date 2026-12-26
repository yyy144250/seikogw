package agentdata

import "github.com/yyy144250/seikogw/internal/store"

// Optimization is a suggestion for an experiment, with evidence in its
// original units. Request links and local watch data stay in the desktop.
type Optimization struct {
	Kind          string   `json:"kind"`
	Action        string   `json:"suggested_action"`
	Hits          int64    `json:"hits"`
	Pairs         int64    `json:"comparable_pairs,omitempty"`
	Part          string   `json:"input_part,omitempty"`
	DeltaBytes    int      `json:"part_delta_bytes,omitempty"`
	RepeatedBytes int64    `json:"repeated_result_bytes,omitempty"`
	Partial       bool     `json:"partial,omitempty"`
	BeforeTokens  int64    `json:"before_input_tokens,omitempty"`
	AfterTokens   int64    `json:"after_input_tokens,omitempty"`
	BeforeRate    *float64 `json:"before_cache_fraction,omitempty"`
	AfterRate     *float64 `json:"after_cache_fraction,omitempty"`
}

func optimization(o *store.CostOpportunity) *Optimization {
	if o == nil {
		return nil
	}
	out := &Optimization{Kind: o.Kind, Hits: o.Hits}
	switch o.Kind {
	case "tool_carry":
		out.Action = "limit_tool_output"
		out.RepeatedBytes, out.Partial = o.Bytes, o.Partial
		return out
	case "input_growth":
		out.BeforeTokens, out.AfterTokens = o.Before, o.After
		out.Action = "narrow_context"
		switch o.Part {
		case "instructions":
			out.Action = "avoid_repeating_instructions"
		case "tools":
			out.Action = "load_tools_on_demand"
		case "messages":
			out.Action = "summarize_history"
		case "results":
			out.Action = "limit_tool_output"
		}
	case "cache_drop":
		out.Action = "stabilize_prefix"
		out.BeforeRate, out.AfterRate = &o.BeforeRate, &o.AfterRate
	default:
		return nil
	}
	out.Pairs = o.Samples
	switch o.Part {
	case "instructions", "tools", "messages", "results":
		out.Part, out.DeltaBytes = o.Part, o.DeltaBytes
	}
	return out
}
