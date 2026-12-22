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

func TestChatViaResponses(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b struct {
			Stream bool
			Input  []struct{ Role string }
			Tools  []struct{ Type string }
		}
		if r.URL.Path != responsesPath || json.NewDecoder(r.Body).Decode(&b) != nil || !b.Stream || len(b.Input) != 2 || b.Input[0].Role != "developer" || len(b.Tools) != 1 || b.Tools[0].Type != "namespace" {
			t.Error("bad conversion")
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, `data: {"type":"response.output_text.delta","delta":"hello"}

data: {"type":"response.output_item.done","item":{"type":"function_call","call_id":"c1","name":"run","arguments":"{}"}}

data: {"type":"response.completed","response":{"usage":{"input_tokens":17,"output_tokens":2},"output":[{"type":"function_call","call_id":"c1","name":"run","arguments":"{}"}]}}

`)
	}))
	defer up.Close()
	c := new(capture)
	h, _, _ := NewTracked(config.Config{Policy: config.Policy{Targets: []config.Target{{Driver: demoDriver(up.URL), ResponsesOnly: true, RequireCompleted: true}}}}, c)
	for _, stream := range []bool{true, false} {
		body := fmt.Sprintf(`{"model":"x","messages":[{"role":"system","content":"hi"},{"role":"user","content":"ok"}],"tools":[{"type":"function","function":{"name":"run"}}],"stream":%t}`, stream)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", chatCompletionsPath, strings.NewReader(body)))
		s := w.Body.String()
		if w.Code != 200 || c.event.Status != 200 || c.event.Input != 17 || !strings.Contains(s, "hello") || strings.Count(s, "c1") != 1 || strings.Contains(s, "[DONE]") != stream || !stream && !json.Valid(w.Body.Bytes()) {
			t.Fatal(s, c.event)
		}
	}
}
