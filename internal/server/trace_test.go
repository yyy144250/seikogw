package server

import (
	"github.com/yyy144250/seikogw/internal/config"
	"github.com/yyy144250/seikogw/internal/insight"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type capture struct{ event insight.Event }

func (c *capture) Record(e insight.Event) { c.event = e }
func TestTrace(t *testing.T) {
	c := new(capture)
	h, _, _ := NewTracked(config.Config{}, c)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/v1/responses", strings.NewReader(`{"model":"x"}`)))
	if c.event.ID == "" || c.event.ID != w.Header().Get("X-Seiko-Request-ID") || c.event.Status != 503 {
		t.Fatal(c)
	}
}
func TestGroupTrace(t *testing.T) {
	u := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(429) }))
	defer u.Close()
	c := new(capture)
	v := config.Target{URL: u.URL, Model: "group/x", UpstreamModel: "x", Key: "private"}
	h, _, _ := NewTracked(config.Config{Policy: config.Policy{Targets: []config.Target{v, v}}}, c)
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/v1/responses", strings.NewReader(`{"model":"group/x"}`)))
	if c.event.Inbound == nil || c.event.Adapted == nil || c.event.Adapted.Total >= c.event.Inbound.Total {
		t.Fatal(c.event.Inbound, c.event.Adapted)
	}
	if w := c.event.Wire; w == nil || len(w.Attempts) != 2 || w.Attempts[0].Status != 429 || w.Attempts[1].Fallback {
		t.Fatal(w)
	}
	if len(c.event.Route) != 2 || c.event.Route[0].Status != 429 {
		t.Fatal(c.event)
	}
}
func TestGrantTrace(t *testing.T) {
	c := new(capture)
	h, _, _ := NewTrackedFor(config.Config{}, c, "buddy")
	r := httptest.NewRequest("POST", "/v1/responses", strings.NewReader(`{"model":"x"}`))
	r.Header.Set("X-Client", "fake")
	h.ServeHTTP(httptest.NewRecorder(), r)
	if c.event.Client != "buddy" {
		t.Fatal(c.event)
	}
}

func TestDriverTraceNeverConsumesRequest(t *testing.T) {
	const raw = `{"reasoning":{"effort":"medium"}}`
	req, _ := http.NewRequest("POST", "http://localhost", strings.NewReader(raw))
	if driverEffort(responsesPath, req) != "medium" {
		t.Fatal("missing driver evidence")
	}
	req.GetBody = nil
	if driverEffort(responsesPath, req) != "unknown" {
		t.Fatal("guessed driver effort")
	}
	b, err := io.ReadAll(req.Body)
	if err != nil || string(b) != raw {
		t.Fatal(err, string(b))
	}
}
