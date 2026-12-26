package agentdata

import (
	"crypto/rand"
	"errors"
	"time"
)

var ErrReference = errors.New("invalid or expired reference")

type reference struct {
	key      string
	snapshot int64
	asOf     time.Time
}

type SessionRank struct {
	Ref         string        `json:"ref"`
	Today       Usage         `json:"today"`
	Context     *Context      `json:"today_context,omitempty"`
	Opportunity *Optimization `json:"today_optimization,omitempty"`
}

type Sessions struct {
	Window
	Count int           `json:"all_session_count"`
	Top   []SessionRank `json:"top_five_by_reported_tokens"`
}

// Keep only the latest list. Repeating this call invalidates prior references.
func (r *Reader) Sessions(now time.Time) (Sessions, error) {
	d, err := r.daily(now)
	if err != nil {
		return Sessions{}, err
	}
	out := Sessions{window(d.Day, now), d.Sessions.Count, []SessionRank{}}
	r.sessions = map[string]reference{}
	for _, s := range d.Sessions.Tokens {
		ref := "s_" + rand.Text()
		r.sessions[ref] = reference{s.Kind, d.Snapshot, out.AsOf}
		row := SessionRank{Ref: ref, Today: r.usage(s.Totals), Context: contextSummary(d.Contexts[s.Kind].Profile)}
		for _, tip := range d.Opportunities {
			if tip.Session == s.Kind {
				row.Opportunity = optimization(&tip.Opportunity)
				break
			}
		}
		out.Top = append(out.Top, row)
	}
	return out, nil
}

type Handoffs struct {
	Matched       int   `json:"matched_returns"`
	Pending       int   `json:"without_return"`
	Unattributed  int   `json:"without_proposal"`
	Ambiguous     int   `json:"ambiguous"`
	Partial       bool  `json:"partial"`
	RepeatedBytes int64 `json:"observed_repeated_result_bytes"`
	UnknownSize   int   `json:"unknown_size"`
}

type Change struct {
	Kind    string `json:"kind"`
	Hits    int64  `json:"hits"`
	Samples int64  `json:"comparable_pairs"`
	Before  int64  `json:"example_before_tokens"`
	After   int64  `json:"example_after_tokens"`
}

type Review struct {
	Ref         string        `json:"ref"`
	AsOf        time.Time     `json:"listed_at"`
	Full        Usage         `json:"entire_session_at_list_snapshot"`
	Categories  Breakdown     `json:"mutually_exclusive_categories"`
	Tools       Handoffs      `json:"tool_handoffs"`
	Comparable  int64         `json:"comparable_input_pairs"`
	Changes     []Change      `json:"input_or_cache_changes"`
	Context     *Context      `json:"session_context,omitempty"`
	Opportunity *Optimization `json:"session_optimization,omitempty"`
}

func (r *Reader) Review(ref string) (Review, error) {
	link, ok := r.sessions[ref]
	if !ok {
		return Review{}, ErrReference
	}
	s, err := r.db.SessionReview(link.key, link.snapshot)
	if err != nil {
		return Review{}, err
	}
	h, c := s.Handoffs, s.Carriage
	out := Review{Ref: ref, AsOf: link.asOf, Full: r.usage(s.Totals), Categories: r.categories(s.Attribution),
		Context:     contextSummary(s.Context.Profile),
		Opportunity: optimization(s.Opportunity),
		Tools:       Handoffs{h.Matched, h.Pending, h.Unattributed, h.Ambiguous, h.Partial || c.Partial, c.Bytes, c.Unknown},
		Comparable:  s.ComparablePairs, Changes: []Change{}}
	for _, f := range s.Findings {
		if f.Kind == "input_growth" || f.Kind == "cache_drop" {
			out.Changes = append(out.Changes, Change{f.Kind, f.Hits, f.Samples, f.Before, f.After})
		}
	}
	return out, nil
}
