package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yyy144250/seikogw/internal/config"
)

type generationPeer struct {
	stream   bool
	fallback int
	body     string
}

func (p generationPeer) RoundTrip(r *http.Request) (*http.Response, error) {
	r.Body.Close()
	w := httptest.NewRecorder()
	if p.fallback != 0 && r.URL.Path == responsesPath {
		w.WriteHeader(p.fallback)
	} else {
		if p.stream {
			w.Header().Set("Content-Type", "text/event-stream")
		} else {
			w.Header().Set("Content-Type", "application/json")
		}
		w.WriteString(p.body)
	}
	return w.Result(), nil
}

func TestGeneration(t *testing.T) {
	frame := func(data string) string { return "data: " + data + "\n\n" }
	chat := func(reason string) string {
		return frame(fmt.Sprintf(`{"choices":[{"delta":{"content":"private"},"finish_reason":"%s"}]}`, reason))
	}
	done := frame("[DONE]")
	msg := func(reason string) string {
		return frame(fmt.Sprintf(`{"type":"message_delta","delta":{"stop_reason":"%s"}}`, reason)) + frame(`{"type":"message_stop"}`)
	}
	complete := frame(`{"type":"response.completed","response":{"status":"completed"}}`)
	incomplete := frame(`{"type":"response.incomplete","response":{"status":"incomplete","incomplete_details":{"reason":"max_output_tokens"}}}`)
	for _, tc := range []struct{ name, path, body, end, reason, result string }{
		{"chat-length", chatCompletionsPath, chat("length") + done, "complete", "truncated", "failure"},
		{"chat-content-filter", chatCompletionsPath, chat("content_filter") + done, "complete", "filtered", "failure"},
		{"chat-tools", chatCompletionsPath, chat("tool_calls") + done, "complete", "tools", "success"},
		{"chat-stop", chatCompletionsPath, chat("stop") + done, "complete", "stop", "success"},
		{"chat-missing", chatCompletionsPath, chat("stop"), "missing", "stop", "unknown"},
		{"chat-conflict", chatCompletionsPath, chat("length") + chat("stop") + done, "complete", "conflict", "unknown"},
		{"chat-private", chatCompletionsPath, chat("private") + done, "complete", "unknown", "unknown"},
		{"chat-json", chatCompletionsPath, `{"choices":[{"message":{"refusal":"private"},"finish_reason":"stop"}]}`, "none", "refused", "failure"},
		{"chat-json-limit", chatCompletionsPath, `{"choices":[{"message":{"content":"private"},"finish_reason":"length"}],"usage":{"prompt_tokens":13,"completion_tokens":2}}`, "none", "truncated", "failure"},
		{"messages-max", messagesPath, msg("max_tokens"), "complete", "truncated", "failure"},
		{"messages-context", messagesPath, msg("model_context_window_exceeded"), "complete", "context_limit", "failure"},
		{"messages-refusal", messagesPath, msg("refusal"), "complete", "refused", "failure"},
		{"messages-stop", messagesPath, msg("end_turn"), "complete", "stop", "success"},
		{"messages-json", messagesPath, `{"type":"message","stop_reason":"tool_use"}`, "none", "tools", "success"},
		{"responses-complete", responsesPath, complete, "complete", "stop", "success"},
		{"responses-limit", responsesPath, incomplete, "incomplete", "truncated", "failure"},
		{"responses-refusal", responsesPath, frame(`{"type":"response.refusal.done","refusal":"private"}`) + complete, "complete", "refused", "failure"},
		{"responses-conflict", responsesPath, complete + incomplete, "unknown", "conflict", "unknown"},
		{"responses-context", responsesPath, frame(`{"type":"response.failed","response":{"error":{"code":"context_length_exceeded"}}}`), "failed", "context_limit", "failure"},
		{"responses-json", responsesPath, `{"status":"completed","output":[{"type":"function_call"}]}`, "none", "tools", "success"},
		{"responses-json-filter", responsesPath, `{"status":"incomplete","incomplete_details":{"reason":"content_filter"}}`, "none", "filtered", "failure"},
		{"responses-json-failed", responsesPath, `{"status":"failed"}`, "none", "failed", "failure"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			url := "http://diagnostic.invalid"
			if tc.path == messagesPath {
				url = "https://api.anthropic.com"
			}
			c := new(capture)
			stream := tc.end != "none"
			cfg := config.Config{Policy: config.Policy{Targets: []config.Target{{URL: url, InputPerMillion: 1, OutputPerMillion: 2}}}}
			h, _, _ := newGateway(cfg, c, "codex", generationPeer{stream: stream, body: tc.body})
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("POST", tc.path, strings.NewReader(fmt.Sprintf(`{"model":"demo","stream":%t,"messages":[{"role":"user","content":"hi"}]}`, stream))))
			e := c.event
			if e.Result() != tc.result || string(e.StreamEnd) != tc.end || e.Generation != tc.reason || w.Code != 200 || w.Body.String() != tc.body || e.Status != 200 || e.Attempts != 1 {
				t.Errorf("HTTP=%d end=%s generation=%s result=%s", w.Code, e.StreamEnd, e.Generation, e.Result())
			}
			if tc.name == "chat-json-limit" && (!e.Known || e.Input != 13 || e.Output != 2 || !e.Priced || e.Cost != 0.000017) {
				t.Errorf("lost usage or pricing %+v", e)
			}
			if b, err := json.Marshal(e); err != nil || strings.Contains(string(b), "private") {
				t.Fatal("captured raw content")
			}
		})
	}
}

func TestGenerationBridge(t *testing.T) {
	for _, status := range []int{405, 501} {
		c := new(capture)
		p := generationPeer{stream: true, fallback: status, body: "data: " + `{"choices":[{"delta":{"content":"hi"},"finish_reason":"length"}]}` + "\n\ndata: [DONE]\n\n"}
		h := NewObserved(p, c)
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", responsesPath, strings.NewReader(`{"model":"demo","input":"ping","stream":true}`)))
		e := c.event
		if e.Result() != "failure" || e.Generation != "truncated" || e.Protocol != chatCompletionsPath || e.Attempts != 2 || e.Wire.Attempts[0].Status != status || e.Wire.Attempts[1].Status != 200 {
			t.Errorf("fallback %d: %+v", status, e)
		}
	}
	c := new(capture)
	h, _, _ := newGateway(config.Config{Policy: config.Policy{Targets: []config.Target{{Driver: demoDriver("http://diagnostic.invalid"), RequireCompleted: true}}}}, c, "codex", chunks{body: "data: " + `{"type":"response.incomplete","response":{"incomplete_details":{"reason":"max_output_tokens"}}}` + "\n\n"})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", responsesPath, strings.NewReader(`{"model":"demo","input":"ping","stream":true}`)))
	e := c.event
	if w.Code != 200 || e.Result() != "failure" || e.Generation != "truncated" || e.Status != 422 || e.Attempts != 1 || e.Wire.Attempts[0].Status != 200 {
		t.Errorf("subscription %+v", e)
	}
}
