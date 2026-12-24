package main

import (
	"github.com/yyy144250/seikogw/internal/config"
	"github.com/yyy144250/seikogw/internal/insight"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestPinnedClients(t *testing.T) {
	d := Desktop{srv: &http.Server{}, address: "127.0.0.1:8080", token: "shared", tracker: &insight.Tracker{Sink: routeSink{}}}
	defer d.clearClients()
	h := d.clients.handler(http.NotFoundHandler())
	for _, name := range []string{"claude", "codex"} {
		up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"model":"` + name + `"}`)) }))
		defer up.Close()
		if _, e := d.pinClient(name, "x", 1, 2, config.Config{Policy: config.Policy{Targets: []config.Target{{URL: up.URL}}}}); e != nil {
			t.Fatal(e)
		}
	}
	// Release both workers together and wait before testing independent disconnects.
	var wg sync.WaitGroup
	start := make(chan struct{})
	for _, name := range []string{"claude", "codex"} {
		token := d.launch[name].token
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < 8; i++ {
				w := httptest.NewRecorder()
				req := httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(`{"model":"x"}`))
				req.Header.Set("Authorization", "Bearer "+token)
				h.ServeHTTP(w, req)
				if w.Code != 200 || !strings.Contains(w.Body.String(), name) {
					t.Errorf("wrong route for %s: %d", name, w.Code)
					return
				}
			}
		}()
	}
	close(start)
	wg.Wait()
	for _, name := range []string{"claude", "codex"} {
		token := d.launch[name].token
		send := func() *httptest.ResponseRecorder {
			w := httptest.NewRecorder()
			r := httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(`{"model":"x"}`))
			r.Header.Set("Authorization", "Bearer "+token)
			h.ServeHTTP(w, r)
			return w
		}
		if w := send(); w.Code != 200 || !strings.Contains(w.Body.String(), name) {
			t.Fatal(w.Code, w.Body.String())
		}
		if e := d.Disconnect(name); e != nil || send().Code != 404 {
			t.Fatal("token still accepted")
		}
	}
}

type routeSink struct{}

func (routeSink) Record(insight.Event) {}
