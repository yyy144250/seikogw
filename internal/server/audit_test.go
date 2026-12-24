package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yyy144250/seikogw/internal/config"
)

func TestAuditFrames(t *testing.T) {
	var r record
	r.observe([]byte(`{"response":{"model":"alias","usage":{"input_tokens":5,"output_tokens":2,"total_tokens":9,"input_tokens_details":{"cached_tokens":6}}}}`))
	r.observe([]byte(`{"model":"second"}`))
	a := r.auditResult("expected")
	if !a.Reported || !a.Different || !a.Changed || !a.TotalMismatch || !a.Invalid {
		t.Fatal(a)
	}
	if a.Detail == nil || a.Detail.Value != 6 || a.Detail.Limit != 5 || a.Total == nil || a.Total.Value != 9 || a.Total.Limit != 7 {
		t.Fatal(a)
	}
	b, _ := json.Marshal(a)
	if strings.Contains(string(b), "alias") {
		t.Fatal("leaked upstream value")
	}
	r = record{}
	r.observe([]byte(`{"message":{"model":"x","usage":{"input_tokens":1,"cache_read_input_tokens":100}}}`))
	if a = r.auditResult("x"); !a.Reported || a.Different || a.Invalid {
		t.Fatal(a)
	}
	if new(record).auditResult("x").Different {
		t.Fatal("missing id")
	}
}
func TestAuditGateway(t *testing.T) {
	u := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"model":"actual","usage":{"prompt_tokens":4,"completion_tokens":2,"total_tokens":6,"prompt_tokens_details":{"cached_tokens":9}}}`))
	}))
	defer u.Close()
	c := new(capture)
	h, _, _ := NewTracked(config.Config{Policy: config.Policy{Targets: []config.Target{{URL: u.URL, Model: "route", UpstreamModel: "actual", Key: "test"}}}}, c)
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(`{"model":"route","messages":[]}`)))
	if a := c.event.Audit; a == nil || !a.Invalid || a.Different || !a.Reported || a.TotalMismatch || c.event.Cached != 4 {
		t.Fatal(c.event, a)
	}
}

func TestAuditTextReference(t *testing.T) {
	u := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"model":"m","usage":{"prompt_tokens":4200,"completion_tokens":2}}`))
	}))
	defer u.Close()
	c := new(capture)
	h, _, _ := NewTracked(config.Config{Policy: config.Policy{Targets: []config.Target{{URL: u.URL, Model: "m", Key: "test"}}}}, c)
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(`{"model":"m","messages":[{"role":"user","content":"`+strings.Repeat(" hello", 1500)+`"}]}`)))
	if a := c.event.Audit; a == nil || a.TextTokens != 1500 || a.TextGap == nil || c.event.Input != 4200 {
		t.Fatal(a)
	}
}
