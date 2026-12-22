package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/config"
)

func TestPlanStreamFormat(t *testing.T) {
	const stream = ": ping\r\n\r\nevent: response.created\r\ndata: {\"type\":\"response.created\"}\r\n\r\ndata: {\"type\":\"response.completed\",\"response\":{\"usage\":{\"input_tokens\":3,\"output_tokens\":2}}}\n\n"
	for _, tc := range []struct {
		header, body string
		code         int
		reason       string
	}{
		{"TEXT/Event-Stream; charset=UTF-8", stream, 200, ""},
		{"application/json", stream, 200, ""},
		{"", stream, 200, ""},
		{"text/plain", stream + strings.Repeat(": padding\n", 10000), 200, ""},
		{"text/html", "<html>private</html>", 502, "网页"},
		{"application/json", `{"error":{"code":"invalid_request_error","message":"private"}}`, 400, "参数"},
		{"application/json", `{"error":{"code":"subscription_sharing_usage_limit_exceeded"}}`, 429, "额度"},
		{"application/json", `{"status":"completed","output":["private"]}`, 502, "JSON"},
		{"text/plain", "data: private\n\n", 502, "格式异常"},
		{"", "", 502, "为空"},
	} {
		t.Run(tc.header+tc.reason, func(t *testing.T) {
			up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tc.header == "" {
					w.Header()["Content-Type"] = nil
				} else {
					w.Header().Set("Content-Type", tc.header)
				}
				w.Write([]byte(tc.body))
			}))
			defer up.Close()
			c := new(capture)
			h, _, _ := NewTracked(config.Config{Policy: config.Policy{Targets: []config.Target{{Driver: demoDriver(up.URL), RequireCompleted: true}}}}, c)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("POST", responsesPath, strings.NewReader(`{"model":"x","stream":true,"input":"hi"}`)))
			if w.Code != tc.code || c.event.Status != tc.code || !strings.Contains(c.event.Failure, tc.reason) || strings.Contains(c.event.Failure+w.Body.String(), "private") {
				t.Fatal(w.Code, c.event)
			}
			if tc.code == 200 && (w.Body.String() != tc.body || c.event.Input != 3 || c.event.Output != 2 || w.Header().Get("Content-Type") != "text/event-stream") {
				t.Fatal("stream changed", c.event)
			}
		})
	}
}

func TestStreamFormatDeadline(t *testing.T) {
	body, writer := io.Pipe()
	defer writer.Close()
	var rec record
	if _, ok := rec.probeStream(body, "", 10*time.Millisecond); ok || rec.failureStatus != 504 {
		t.Fatal(rec.failure)
	}
}
