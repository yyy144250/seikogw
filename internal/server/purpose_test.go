package server

import (
	"net/http"
	"testing"
)

func TestPurposeSignals(t *testing.T) {
	for _, c := range []struct{ turn, sub, client, want string }{
		{"", "", "", ""}, {"{bad", "", "", ""}, {`{"thread_source":"thread_description"}`, "", "", "description"},
		{"", "review", "", "review"}, {"", "guardian", "", "approval"}, {"", "PRIVATE", "", "unknown"},
		{"", "memgen", `{"thread_source":"ambient_suggestions"}`, "unknown"},
		{"", "", `{"x-codex-turn-metadata":"{\"thread_source\":\"thread_title\"}"}`, "title"},
		{"", "", `{"x-openai-subagent":"collab_spawn","ignored":1}`, "subagent"},
	} {
		h := http.Header{}
		h.Set("X-OpenAI-Subagent", c.sub)
		h.Set("X-Codex-Turn-Metadata", c.turn)
		if k, s := codexPurpose(h, false, []byte(c.client)); k != c.want || s == "PRIVATE" {
			t.Errorf("%v: %q/%q", c, k, s)
		}
	}
}
