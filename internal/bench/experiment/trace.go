package experiment

import (
	"encoding/json"
	"github.com/yyy144250/seikogw/internal/trace"
)

// Each request describes ingress and wire attempts. Received is a separate
// observation at the loopback destination, in arrival order.
type Evidence struct {
	TrialID   string
	Accepted  int
	Truncated bool
	Requests  []Request
	Received  []Receipt
}
type Request struct {
	Model            string
	Status, Attempts int
	Wire             trace.Trace
	Usage            *Usage
}
type Usage struct {
	Input, Output int64
	Source        string
}

func (u *Usage) UnmarshalJSON(data []byte) error {
	var fields struct {
		Input, Output *int64
		Source        string
	}
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	*u = Usage{}
	if fields.Input != nil && fields.Output != nil {
		candidate := Usage{*fields.Input, *fields.Output, fields.Source}
		if candidate.Known() {
			*u = candidate
		}
	}
	return nil
}
func (u *Usage) Known() bool {
	return u != nil && u.Source == "fixture" && u.Input >= 0 && u.Output >= 0 && u.Input <= 1<<40 && u.Output <= 1<<40
}

type Receipt struct{ Model, Protocol, Effort string }

func (e *Evidence) Gap(c Config, t Trial) string {
	if e == nil || len(e.Requests) == 0 {
		return "no_requests"
	}
	if e.TrialID != t.ID || e.Truncated || e.Accepted != len(e.Requests) || e.Accepted > c.RequestLimit {
		return "request_evidence"
	}
	i := 0
	for _, r := range e.Requests {
		if r.Model != c.Model || r.Wire.Inbound != t.Effort {
			return "ingress_mismatch"
		}
		if r.Wire.Truncated || r.Attempts != len(r.Wire.Attempts) || r.Attempts < 1 || r.Attempts > 2 || r.Status != 200 {
			return "incomplete_trace"
		}
		for j, a := range r.Wire.Attempts {
			if i >= len(e.Received) {
				return "missing_receipt"
			}
			got := e.Received[i]
			i++
			if a.Effort != t.Effort || got.Effort != t.Effort || got.Model != c.Model || got.Protocol != a.Protocol {
				return "receiver_mismatch"
			}
			expectedPath := "/v1/responses"
			if j == 1 {
				expectedPath = "/v1/chat/completions"
			}
			if a.Relay || a.Fallback != (j == 1) || a.Protocol != expectedPath {
				return "protocol_mismatch"
			}
			last := j == r.Attempts-1
			if last && a.Status != 200 || !last && a.Status != 405 && a.Status != 501 {
				return "protocol_mismatch"
			}
		}
	}
	if i != len(e.Received) {
		return "unexpected_receipt"
	}
	return ""
}
