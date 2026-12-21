package server

import (
	"github.com/yyy144250/seikogw/internal/codebuddy"
	"github.com/yyy144250/seikogw/internal/config"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type buddyMock struct {
	t     *testing.T
	calls int
}

func (m *buddyMock) RoundTrip(r *http.Request) (*http.Response, error) {
	m.calls++
	if r.URL.String() != codebuddy.Base+"/chat/completions" || r.Header.Get("Authorization") != "Bearer ck_test" {
		m.t.Error("路由或鉴权不匹配")
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"choices":[]}`))}, nil
}
func TestBuddyChat(t *testing.T) {
	cfg := config.Config{GatewayKey: "local", UpstreamURL: codebuddy.Base, UpstreamKey: "ck_test"}
	mock := &buddyMock{t: t}
	g := &gateway{gate: newGate(cfg), client: http.Client{Transport: mock}}
	g.pool.Store(newPool(cfg))
	for path, want := range map[string]int{chatCompletionsPath: 200, responsesPath: 400} {
		r := httptest.NewRequest("POST", path, strings.NewReader(`{"model":"demo"}`))
		r.Header.Set("Authorization", "Bearer local")
		w := httptest.NewRecorder()
		g.handle(w, r)
		if w.Code != want {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	if mock.calls != 1 {
		t.Fatal(mock.calls)
	}
}
