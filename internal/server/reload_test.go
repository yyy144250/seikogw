package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/config"
)

// 让第一条请求停在上游，再切到空池，验证新旧请求彼此独立。
func TestReloadRoutes(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-release
		w.Write([]byte("{}"))
	}))
	defer srv.Close()
	defer func() {
		select {
		case <-release:
		default:
			close(release)
		}
	}()
	cfg := config.Config{UpstreamURL: srv.URL, Policy: config.Policy{Clients: []config.Client{{Key: "demo", Quota: 2}}}}
	h, replace := NewReloadable(cfg)
	send := func() int {
		r := httptest.NewRequest("POST", "/v1/responses", strings.NewReader(`{"model":"demo"}`))
		r.Header.Set("Authorization", "Bearer demo")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	done := make(chan int, 1)
	go func() { done <- send() }()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("请求未进入旧池")
	}
	cfg.UpstreamURL = ""
	replace(cfg)
	if code := send(); code != 503 {
		t.Fatalf("新池应为空，得到 %d", code)
	}
	close(release)
	if code := <-done; code != 200 {
		t.Fatal(code)
	}
	replace(cfg)
	if code := send(); code != 429 {
		t.Fatalf("刷新不应重置额度，得到 %d", code)
	}
}
