package insight

import (
	"cmp"
	"slices"
)

// Handoffs accepts one resolved session in any order. Only local request
// references leave the matcher. A result is evidence of carriage, not success.
type Handoffs struct {
	calls   map[string]*exchange
	partial bool
}

type exchange struct {
	proposal, result, digest, name string
	at, returned                   int64
	duration                       float64
	conflict, tied                 bool
}

type Handoff struct {
	Proposed, Returned string
	At, ReturnAt       int64
}

type HandoffReport struct {
	Matched, Pending, Unattributed, Ambiguous int
	Partial                                   bool
	Samples                                   []Handoff
}

func (h *Handoffs) slot(id string) *exchange {
	if h.calls == nil {
		h.calls = make(map[string]*exchange)
	}
	if c := h.calls[id]; c != nil {
		return c
	}
	if id == "" || len(h.calls) >= 10000 {
		h.partial = true
		return nil
	}
	c := &exchange{}
	h.calls[id] = c
	return c
}

func (c *exchange) declaration(t Tool) {
	if t.Conflict {
		c.conflict = true
	}
	if t.Name == "" || t.Name == "unknown" || t.Name == "other" {
		return
	}
	if c.name != "" && c.name != t.Name {
		c.conflict = true
	}
	c.name = t.Name
}

func (h *Handoffs) Observe(e *Event) {
	if e.ID == "" {
		h.partial = true
		return
	}
	// Older journal entries do not say whether the capture cap was exceeded.
	if len(e.Tools) >= 128 || len(e.Requested) >= 128 || e.Generation == GenTools && len(e.Requested) == 0 {
		h.partial = true
	}
	for _, t := range e.Requested {
		c := h.slot(t.ID)
		if c == nil {
			continue
		}
		c.declaration(t)
		if c.proposal != "" && c.proposal != e.ID {
			c.conflict = true
		}
		c.proposal, c.at, c.duration = e.ID, e.At, e.DurationMS
	}
	for _, t := range e.Tools {
		c := h.slot(t.ID)
		if c == nil {
			continue
		}
		c.declaration(t)
		if t.Result == "" || c.result != "" && c.digest != t.Result {
			c.conflict = true
		}
		// Keep only the earliest carrier. A tie gives no unique first request.
		if c.result == "" || e.At < c.returned {
			c.result, c.returned, c.digest = e.ID, e.At, t.Result
			c.tied = false
		} else if e.At == c.returned && c.result != e.ID {
			c.tied = true
		}
	}
}

func (h *Handoffs) Report() HandoffReport {
	r := HandoffReport{Partial: h.partial}
	for _, c := range h.calls {
		switch {
		case c.conflict || c.tied:
			r.Ambiguous++
		case c.proposal == "":
			r.Unattributed++
		case c.result == "":
			r.Pending++
		case c.proposal == c.result || c.duration < 0 || float64(c.returned-c.at) <= c.duration:
			r.Ambiguous++
		default:
			r.Matched++
			r.Samples = append(r.Samples, Handoff{c.proposal, c.result, c.at, c.returned})
		}
	}
	slices.SortFunc(r.Samples, func(a, b Handoff) int {
		return cmp.Or(cmp.Compare(b.ReturnAt, a.ReturnAt), cmp.Compare(a.Returned, b.Returned), cmp.Compare(a.Proposed, b.Proposed))
	})
	// Several parallel tools can share both endpoints.
	r.Samples = slices.Compact(r.Samples)
	r.Samples = r.Samples[:min(len(r.Samples), 6)]
	return r
}
