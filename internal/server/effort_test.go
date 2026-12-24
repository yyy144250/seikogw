package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yyy144250/seikogw/internal/config"
)

func TestEffortAtReceiver(t *testing.T) {
	for _, code := range []int{200, 401, 405, 501} {
		t.Run(fmt.Sprint(code), func(t *testing.T) {
			var paths []string
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				paths = append(paths, r.URL.Path)
				var body struct {
					Reasoning *struct{ Effort string }
					Effort    string `json:"reasoning_effort"`
					Max       int    `json:"max_tokens"`
					Limit     int    `json:"max_output_tokens"`
					Tools     []struct {
						Name     string
						Function struct{ Name string }
					}
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body.Tools) != 1 {
					t.Error("missing tool or invalid payload", err)
					w.WriteHeader(400)
					return
				}
				switch r.URL.Path {
				case responsesPath:
					if body.Reasoning == nil || body.Reasoning.Effort != "high" || body.Limit != 128 || body.Tools[0].Name != "read_demo" {
						t.Error("native parameters changed")
					}
					w.WriteHeader(code)
					fmt.Fprint(w, `{"object":"response","status":"completed","output":[]}`)
				case chatCompletionsPath:
					if body.Effort != "high" || body.Reasoning != nil || body.Max != 128 || body.Tools[0].Function.Name != "read_demo" {
						t.Errorf("wrong chat parameters: effort=%q max=%d tool=%q", body.Effort, body.Max, body.Tools[0].Function.Name)
					}
					fmt.Fprint(w, `{"choices":[{"message":{"content":"ok"},"finish_reason":"stop"}]}`)
				default:
					t.Error("unexpected protocol")
				}
			}))
			c := new(capture)
			h, _, _ := NewTracked(config.Config{UpstreamURL: s.URL, GatewayKey: "test"}, c)
			r := httptest.NewRequest(http.MethodPost, responsesPath, strings.NewReader(`{"model":"demo","input":"hi","reasoning":{"effort":"high"},"max_output_tokens":128,"tools":[{"type":"function","name":"read_demo"}]}`))
			r.Header.Set("Authorization", "Bearer test")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			s.Close()
			want, status := responsesPath, code
			if code == 405 || code == 501 {
				want += "," + chatCompletionsPath
				status = 200
			}
			wire := c.event.Wire
			if wire == nil || wire.Inbound != "high" || len(wire.Attempts) != len(paths) {
				t.Fatal(wire)
			}
			for i, a := range wire.Attempts {
				if a.Effort != "high" || a.Protocol != paths[i] || a.Fallback != (i == 1) || i == 0 && a.Status != code || i == 1 && a.Status != 200 {
					t.Fatal(i, a)
				}
			}
			if strings.Join(paths, ",") != want || w.Code != status {
				t.Fatal(paths, w.Code)
			}
		})
	}
}
