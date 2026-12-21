package server

import (
	"github.com/yyy144250/seikogw/internal/config"
	"github.com/yyy144250/seikogw/internal/insight"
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
