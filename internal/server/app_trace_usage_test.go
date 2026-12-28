package server

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// A downstream Agent prices regular input differently from cached input.
// Synthesizing a zero for an unreported field changes its estimated spend.
func TestTraceOptionalUsage(t *testing.T) {
	for _, tc := range []struct {
		name, details string
		cache, reason bool
	}{
		{"missing", "", false, false},
		{"cache", `,"input_tokens_details":{"cached_tokens":0}`, true, false},
		{"reason", `,"output_tokens_details":{"reasoning_tokens":0}`, false, true},
		{"both", `,"input_tokens_details":{"cached_tokens":3},"output_tokens_details":{"reasoning_tokens":1}`, true, true},
	} {
		for _, stream := range []bool{false, true} {
			t.Run(tc.name, func(t *testing.T) {
				body := `data: {"type":"response.completed","response":{"status":"completed","output":[{"type":"message","content":[{"type":"output_text","text":"ok"}]}],"usage":{"input_tokens":5,"output_tokens":2` + tc.details + "}}}\n\n"
				rec := &record{start: time.Now(), path: "/v1/chat/completions"}
				w := httptest.NewRecorder()
				if err := fromResponses(w, strings.NewReader(body), rec, "test", stream); err != nil {
					t.Fatal(err)
				}
				reply := w.Body.String()
				if !strings.Contains(reply, `"prompt_tokens":5`) ||
					strings.Contains(reply, `"cached_tokens"`) != tc.cache || strings.Contains(reply, `"reasoning_tokens"`) != tc.reason {
					t.Fatalf("stream=%v usage presence changed: %s", stream, reply)
				}
			})
		}
	}
}
