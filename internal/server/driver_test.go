package server

import (
	"context"
	"github.com/yyy144250/seikogw/internal/config"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type demoDriver string

func (d demoDriver) Build(ctx context.Context, path string, b []byte, stream bool) (*http.Request, error) {
	return http.NewRequestWithContext(ctx, "POST", string(d)+path, strings.NewReader(string(b)))
}
func TestDriverTerminal(t *testing.T) {
	for _, kind := range []string{"response.failed", "response.completed", "response.incomplete", "response.created"} {
		up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "" {
				t.Error("client key leaked")
			}
			w.Header().Set("Content-Type", "text/event-stream")
			w.Write([]byte("data: {\"type\":\"" + kind + "\"}\n\n"))
		}))
		c := new(capture)
		h, _, _ := NewTracked(config.Config{GatewayKey: "local", Policy: config.Policy{Targets: []config.Target{{Driver: demoDriver(up.URL), RequireCompleted: true}}}}, c)
		req := httptest.NewRequest("POST", responsesPath, strings.NewReader(`{"model":"x","stream":true,"input":"hi"}`))
		req.Header.Set("Authorization", "Bearer local")
		h.ServeHTTP(httptest.NewRecorder(), req)
		up.Close()
		if (c.event.Status == 200) != (kind == "response.completed") || c.event.Attempts != 1 {
			t.Fatal(kind, c.event.Status)
		}
	}
}

func TestDedicatedRouteRecovery(t *testing.T) {
	for _, tc := range []struct {
		data   string
		status int
		cool   bool
	}{
		{`{"type":"response.failed","response":{"error":{"code":"invalid_request_error","message":"private"}}}`, 400, false},
		{`{"type":"response.incomplete"}`, 422, false},
		{`{"type":"error","code":"subscription_sharing_usage_limit_exceeded"}`, 429, true},
		{`{"type":"response.created"}`, 502, true},
	} {
		up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/event-stream")
			w.Write([]byte("data: " + tc.data + "\n\n"))
		}))
		c := new(capture)
		h, _, _ := NewTracked(config.Config{Policy: config.Policy{Targets: []config.Target{{Model: "x", Driver: demoDriver(up.URL), RequireCompleted: true}}}}, c)
		for i := 0; i < 4; i++ {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("POST", responsesPath, strings.NewReader(`{"model":"x","stream":true,"input":"hi"}`)))
			if c.event.Failure == "" || strings.Contains(c.event.Failure, "private") {
				t.Fatal(c.event)
			}
			if tc.cool && (i >= 3 || tc.status == 429 && i > 0) {
				if w.Code != 503 || w.Header().Get("Retry-After") == "" || c.event.Attempts != 0 || !strings.Contains(c.event.Failure, "冷却") {
					t.Fatal(c.event)
				}
			} else if c.event.Status != tc.status || c.event.Attempts != 1 {
				t.Fatal(c.event)
			}
		}
		up.Close()
	}
}
