package server

import (
	"bytes"
	"encoding/json"
	"github.com/yyy144250/seikogw/internal/insight"
)

// Observe existing SSE frames without retaining data or affecting forwarding.
// Conflicting evidence is sticky. A Chat sentinel is not a Responses terminal.
func (r *record) observeEnd(data []byte) {
	if r.end == "" || r.end == insight.Uncertain {
		return
	}
	var next insight.StreamEnd
	if bytes.Equal(bytes.TrimSpace(data), []byte("[DONE]")) {
		if r.protocol != chatCompletionsPath {
			return
		}
		next = insight.Completed
	} else {
		var v struct {
			Type     string
			Error    json.RawMessage
			Response struct{ Status string }
		}
		if json.Unmarshal(data, &v) != nil {
			r.end, r.generation = insight.Uncertain, insight.GenUnknown
			return
		}
		switch {
		case v.Type == "error" || len(v.Error) > 0 && string(v.Error) != "null":
			next = insight.StreamFailed
		case r.protocol == responsesPath:
			switch v.Type {
			case "response.completed":
				if v.Response.Status != "" && v.Response.Status != "completed" {
					next = insight.Uncertain
				} else {
					next = insight.Completed
				}
			case "response.failed":
				next = insight.StreamFailed
			case "response.incomplete":
				next = insight.Incomplete
			}
		case r.protocol == messagesPath && v.Type == "message_stop":
			next = insight.Completed
		}
	}
	if next == "" && r.end == insight.Completed {
		// A later payload contradicts a terminal marker. Comment heartbeats
		// never reach this observer.
		next = insight.Uncertain
	}
	if next != "" {
		if r.end != insight.MissingEnd {
			next = insight.Uncertain
		}
		if next == insight.Uncertain {
			r.generation = insight.GenConflict
		}
		r.end = next
	}
}
