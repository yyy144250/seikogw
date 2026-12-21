package server

import (
	"fmt"
	"github.com/yyy144250/seikogw/internal/config"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestBridgeStream(t *testing.T) {
	for _, end := range []bool{true, false} {
		w := httptest.NewRecorder()
		r := &record{path: responsesPath, start: time.Now()}
		b := "data: " + `{"choices":[{"delta":{"content":"yes"},"finish_reason":"stop"}],"usage":{"prompt_tokens":2,"completion_tokens":1}}` + "\n\n"
		if end {
			b += "data: [DONE]\n\n"
		}
		e := bridgeStream(w, strings.NewReader(b), r, "alias")
		if end != (e == nil) || strings.Contains(w.Body.String(), "response.completed") != end || end && (!r.known || r.input != 2) {
			t.Fatal(w.Body.String(), e)
		}
	}
}

func TestProtocolFallback(t *testing.T) {
	for _, code := range []int{401, 404, 405, 501} {
		calls := 0
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == responsesPath {
				w.WriteHeader(code)
				return
			}
			if r.URL.Path != chatCompletionsPath {
				t.Error("unexpected path")
			}
			calls++
			fmt.Fprint(w, `{"choices":[{"message":{"content":"yes"},"finish_reason":"stop"}]}`)
		}))
		h := New(config.Config{UpstreamURL: s.URL, GatewayKey: "test"})
		r := httptest.NewRequest("POST", responsesPath, strings.NewReader(`{"model":"demo","input":"hi"}`))
		r.Header.Set("Authorization", "Bearer test")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		s.Close()
		if code == 405 || code == 501 {
			if calls != 1 || w.Code != 200 || !strings.Contains(w.Body.String(), "output_text") {
				t.Fatal(code, w.Body.String())
			}
		} else if calls != 0 || w.Code != code {
			t.Fatal(code, calls, w.Code)
		}
	}
}
