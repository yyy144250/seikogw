package benchbridge

import (
	"encoding/json"
	"io"
	"net/http"
	"sync"

	exp "github.com/yyy144250/seikogw/internal/bench/experiment"
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/trace"
)

type observer struct {
	mu       sync.Mutex
	evidence exp.Evidence
}

func (o *observer) Record(e insight.Event) {
	o.mu.Lock()
	defer o.mu.Unlock()
	v := &o.evidence
	if len(v.Requests) >= 101 || e.Task.Name != v.TrialID {
		v.Truncated = true
		return
	}
	r := exp.Request{Model: e.Model, Status: e.Status, Attempts: e.Attempts}
	if e.Wire != nil {
		r.Wire = *e.Wire
	}
	if e.Known {
		r.Usage = &exp.Usage{Input: e.Input, Output: e.Output, Source: "fixture"}
	}
	v.Requests = append(v.Requests, r)
}

func (o *observer) receive(r *http.Request) {
	var body struct {
		Model     string
		Reasoning struct{ Effort string }
		Effort    string `json:"reasoning_effort"`
	}
	effort := "unknown"
	if json.NewDecoder(io.LimitReader(r.Body, trace.MaxBytes)).Decode(&body) == nil {
		effort = body.Reasoning.Effort
		if r.URL.Path == "/v1/chat/completions" {
			effort = body.Effort
		}
		switch effort {
		case "":
			effort = "unset"
		case "medium", "high", "low", "none", "minimal", "xhigh":
		default:
			effort = "other"
		}
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	v := &o.evidence
	if len(v.Received) >= 200 {
		v.Truncated = true
		return
	}
	v.Received = append(v.Received, exp.Receipt{Model: body.Model, Protocol: r.URL.Path, Effort: effort})
}
func (o *observer) finish(n int) *exp.Evidence {
	o.mu.Lock()
	defer o.mu.Unlock()
	v := o.evidence
	v.Accepted = n
	return &v
}
