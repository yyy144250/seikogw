// Package trace records bounded protocol evidence without retaining request data.
package trace

import (
	"encoding/json"
	"github.com/tidwall/gjson"
)

const MaxBytes = 2 << 20
const maxAttempts = 32

type Trace struct {
	Inbound   string
	Attempts  []Attempt
	Truncated bool `json:",omitempty"`
}

type Attempt struct {
	Protocol string
	Effort   string
	Status   int
	Fallback bool `json:",omitempty"`
	Relay    bool `json:",omitempty"`
}

// Effort never stores an arbitrary client-provided string. "none" is an
// explicit setting, distinct from an absent field and unavailable evidence.
func Effort(path string, body []byte) string {
	if len(body) > MaxBytes || !json.Valid(body) {
		return "unknown"
	}
	var field string
	switch path {
	case "/v1/responses":
		field = "reasoning.effort"
	case "/v1/chat/completions":
		field = "reasoning_effort"
	default:
		return "unknown"
	}
	v := gjson.GetBytes(body, field)
	if v.Type == gjson.Null {
		return "unset"
	}
	if knownEffort(v.Str) {
		return v.Str
	}
	return "other"
}

func knownEffort(value string) bool {
	switch value {
	case "none", "minimal", "low", "medium", "high", "xhigh", "max", "ultra", "persistent":
		return true
	default:
		return false
	}
}

func (t *Trace) Add(a Attempt) {
	if len(t.Attempts) >= maxAttempts {
		t.Truncated = true
		return
	}
	t.Attempts = append(t.Attempts, a)
}
