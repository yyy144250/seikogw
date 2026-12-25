package server

import (
	"encoding/json"
	"net/http"
	"strings"
)

// These are hints supplied by a bound client, never authorization or user identity.
// Keep only fixed categories. Never persist unknown labels or raw metadata.
func codexPurpose(h http.Header, compact bool, client purposeMetadata) (string, string) {
	if compact {
		return "compact", "endpoint"
	}
	var kind, source string
	add := func(v, via string) {
		if v == "" {
			return
		}
		k := purposeCode(v)
		if kind == "" {
			kind, source = k, via
			return
		}
		if k != kind {
			kind, source = "unknown", "conflict"
		}
	}
	turn := func(s string) {
		var m struct {
			Source string `json:"thread_source"`
			Sub    string `json:"subagent_kind"`
		}
		if len(s) > 8192 || json.Unmarshal([]byte(s), &m) != nil {
			return
		}
		add(m.Source, "thread")
		add(m.Sub, "subagent")
	}
	for _, v := range h.Values("X-Codex-Turn-Metadata") {
		turn(v)
	}
	for _, v := range h.Values("X-Openai-Subagent") {
		add(v, "subagent")
	}
	if len(client) > 0 && len(client) <= 32768 {
		var m map[string]json.RawMessage
		if json.Unmarshal(client, &m) == nil {
			for name, v := range m {
				var s string
				if json.Unmarshal(v, &s) != nil {
					continue
				}
				switch strings.ToLower(name) {
				case "x-codex-turn-metadata":
					turn(s)
				case "thread_source":
					add(s, "thread")
				case "x-openai-subagent", "subagent_kind":
					add(s, "subagent")
				}
			}
		}
	}
	return kind, source
}
func purposeCode(v string) string {
	switch v {
	case "thread_title", "thread_title_reconsideration":
		return "title"
	case "thread_description":
		return "description"
	case "ambient_suggestions":
		return "suggestion"
	case "ambient_suggestion_safety":
		return "safety"
	case "guardian":
		return "approval"
	case "review":
		return "review"
	case "compact", "compaction":
		return "compact"
	case "memory_consolidation", "memgen":
		return "memory"
	case "collab_spawn", "thread_spawn":
		return "subagent"
	case "user", "user_turn":
		return "ordinary"
	}
	return "unknown"
}

// Ignore oversized metadata without changing validation of the original request.
type purposeMetadata []byte

func (m *purposeMetadata) UnmarshalJSON(data []byte) error {
	*m = nil
	if len(data) <= 32768 {
		*m = append(*m, data...)
	}
	return nil
}
