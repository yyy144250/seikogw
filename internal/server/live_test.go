package server

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
)

func TestLiveLifecycle(t *testing.T) {
	for _, tc := range []string{"stream", "cancel", "fallback", "interrupted"} {
		t.Run(tc, func(t *testing.T) {
			m := new(LiveMonitor)
			sink := new(capture)
			body, pipe := io.Pipe()
			defer pipe.Close()
			sent := make(chan struct{})
			release := make(chan struct{})
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			h := m.Handler(NewObserved(loginTransport(func(r *http.Request) (*http.Response, error) {
				if tc == "fallback" && strings.HasSuffix(r.URL.Path, "/responses") {
					return &http.Response{StatusCode: 405, Body: http.NoBody}, nil
				}
				close(sent)
				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				case <-release:
					return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/event-stream"}}, Body: body}, nil
				}
			}), sink))
			w := httptest.NewRecorder()
			r := httptest.NewRequestWithContext(ctx, "POST", responsesPath, strings.NewReader(`{"model":"demo","input":"private","stream":true,"reasoning":{"effort":"high"}}`))
			done := make(chan struct{})
			go func() { defer close(done); h.ServeHTTP(w, r) }()
			select {
			case <-sent:
			case <-ctx.Done():
				t.Fatal("no outbound")
			}
			s := m.Snapshot()
			if s.Total != 1 || len(s.Calls) != 1 {
				t.Fatal(s)
			}
			c := s.Calls[0]
			n := 1
			if tc == "fallback" {
				n = 2
			}
			if c.Attempts != n || c.Stage != "waiting" || c.Effort != "high" || c.ID == "" || c.Model != "demo" {
				t.Fatal(c)
			}
			if tc == "cancel" {
				cancel()
			} else {
				close(release)
				if tc == "fallback" {
					io.WriteString(pipe, "data: [DONE]\n\n")
				} else {
					io.WriteString(pipe, "data: {\"type\":\"response.output_text.delta\",\"delta\":\"private\"}\n\n")
					io.WriteString(pipe, ": heartbeat\n\n") // next read => first event already parsed
					observed := m.Snapshot()
					if len(observed.Calls) != 1 || observed.Calls[0].Stage != "content" || observed.Calls[0].FirstMS <= 0 {
						t.Fatal(observed)
					}
					if tc == "stream" {
						io.WriteString(pipe, "data: {\"type\":\"response.completed\"}\n\n")
					}
				}
				pipe.Close()
			}
			select {
			case <-done:
			case <-time.After(time.Second):
				t.Fatal("handler hung")
			}
			s = m.Snapshot()
			if s.Total != 0 || len(s.Calls) != 0 || s.LastID != c.ID || c.ID != sink.event.ID || sink.event.Attempts != n {
				t.Fatal(s, sink.event)
			}
			if tc == "interrupted" && sink.event.Result() == "success" || tc == "cancel" && sink.event.Status != 499 {
				t.Fatal(sink.event)
			}
		})
	}
}
func TestLiveBoundedParallel(t *testing.T) {
	m := new(LiveMonitor)
	ctx := context.WithValue(context.Background(), liveKey{}, m)
	var wg sync.WaitGroup
	const total = liveLimit + 25
	for i := 0; i < total; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ticket := observe(ctx, &insight.Event{ID: fmt.Sprint(i), Model: strings.Repeat("x", 300)})
			ticket.update(func(c *LiveCall) { c.Stage = "test" })
		}()
	}
	wg.Wait()
	s := m.Snapshot()
	if s.Total != total || len(s.Calls) != liveLimit || s.Calls[0].Model != "…" {
		t.Fatal(s)
	}
	for i := 0; i < total; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); liveTicket{m, fmt.Sprint(i)}.finish(); m.Snapshot() }()
	}
	wg.Wait()
	if s := m.Snapshot(); s.Total != 0 || len(s.Calls) != 0 {
		t.Fatal(s)
	}
}
