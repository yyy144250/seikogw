package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/store"
)

// Exercise the desktop entry and journal, not just the protocol adapter.
func TestActivityFlow(t *testing.T) {
	var scenario atomic.Int32
	var hits atomic.Int32
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if strings.HasSuffix(r.URL.Path, "chat/completions") {
			fmt.Fprint(w, `{"choices":[{"message":{"content":"ok","role":"assistant"},"finish_reason":"stop"}],"usage":{"prompt_tokens":26,"completion_tokens":8}}`)
			return
		}
		switch n := scenario.Load(); n {
		case 401, 405, 501, 429:
			w.WriteHeader(int(n))
		case 1:
			fmt.Fprint(w, `{"object":"response","status":"completed","output":[]}`)
		case 2:
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprint(w, "data: "+`{"type":"response.completed","response":{"status":"completed","usage":{"input_tokens":26,"output_tokens":8}}}`+"\n\n")
		case 3:
			fmt.Fprint(w, "<html>unexpected</html>")
		default:
			fmt.Fprint(w, `{"object":"response","status":"completed","output":[],"usage":{"input_tokens":26,"output_tokens":8}}`)
		}
	}))
	defer up.Close()
	d, _, model := buddyFixture(t, up.URL)
	if err := d.StartUnified(freeCatalogPort(t)); err != nil {
		t.Fatal(err)
	}
	id, err := d.CreateRun("本机协议检查", "codex", model, 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		scenario, status, attempts int
		known                      bool
	}{
		{1, 200, 1, false}, {2, 200, 1, true}, {3, 502, 1, false}, {429, 429, 1, false}, {501, 200, 2, true}, {405, 200, 2, true}, {401, 401, 1, false}, {200, 200, 1, true},
	} {
		scenario.Store(int32(c.scenario))
		if err = d.Reload(); err != nil {
			t.Fatal(err)
		}
		hits.Store(0)
		body := fmt.Sprintf(`{"model":%q,"stream":%t,"input":"test","reasoning":{"effort":"high"}}`, model, c.scenario == 2 || c.scenario == 3)
		r, err := http.NewRequest("POST", "http://"+d.address+"/v1/responses", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		r.Header.Set("Authorization", "Bearer "+d.runs[id].launch.token)
		r.Header.Set("X-Seiko-Session", "test-session")
		res, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		io.Copy(io.Discard, res.Body)
		res.Body.Close()
		if res.StatusCode != c.status || int(hits.Load()) != c.attempts {
			t.Fatalf("scenario %d: status=%d hits=%d", c.scenario, res.StatusCode, hits.Load())
		}
		requestID := res.Header.Get("X-Seiko-Request-ID")
		end := time.Now().Add(3 * time.Second)
		for {
			p, err := d.Activity(store.ActivityQuery{Task: id, ID: requestID})
			if err != nil {
				t.Fatal(err)
			}
			if p.Count == 1 {
				v := p.Rows[0]
				if v.StreamRequested == nil || *v.StreamRequested != (c.scenario == 2 || c.scenario == 3) || c.scenario == 3 && !strings.Contains(v.Failure, "流式") {
					t.Fatal("missing stream evidence")
				}
				if v.Status != c.status || v.Client != "codex" || v.Model != model || v.Upstream != "demo" || v.Known != c.known || v.Known && (v.Input != 26 || v.Output != 8) || v.Wire == nil || v.Wire.Inbound != "high" || len(v.Wire.Attempts) != c.attempts || p.Fallbacks != c.attempts-1 {
					t.Fatalf("scenario %d: %+v", c.scenario, v)
				}
				for _, a := range v.Wire.Attempts {
					if a.Effort != "high" {
						t.Fatal("effort lost")
					}
				}
				break
			}
			if time.Now().After(end) {
				t.Fatal("missing activity")
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	d.Stop()
	overview, err := new(Desktop).Overview(0, 0)
	if err != nil || len(overview.Recent) != 8 || overview.Recent[0].Status != 200 || overview.Recent[1].Status != 401 {
		t.Fatal("wrong recent order", err)
	}
}
