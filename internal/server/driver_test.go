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
