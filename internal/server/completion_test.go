package server

import (
	"context"
	"github.com/yyy144250/seikogw/internal/config"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/iotest"
)

type chunks struct {
	body   string
	cancel context.CancelFunc
}

func (s chunks) RoundTrip(r *http.Request) (*http.Response, error) {
	r.Body.Close()
	if s.cancel != nil {
		s.cancel()
	}
	return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/event-stream"}}, Body: io.NopCloser(iotest.OneByteReader(strings.NewReader(s.body)))}, nil
}
func TestNativeEnd(t *testing.T) {
	const done = "data: {\"type\":\r\ndata: \"response.completed\"}\r\n\r\n"
	const failed = "data: {\"type\":\"response.failed\"}\n\n"
	for _, tc := range []struct{ path, end, want string }{
		{responsesPath, done, "complete"}, {responsesPath, "", "missing"}, {responsesPath, failed, "failed"},
		{responsesPath, "data: {\"type\":\"response.incomplete\"}\n\n", "incomplete"},
		{responsesPath, strings.TrimSuffix(done, "\r\n"), "missing"},
		{responsesPath, done + "data: {\"type\":\"response.output_text.delta\"}\n\n", "unknown"},
		{responsesPath, done + failed, "unknown"}, {responsesPath, done + done, "unknown"},
		{responsesPath, "data: [DONE]\n\n", "missing"}, {responsesPath, "", "canceled"},
		{chatCompletionsPath, "data: [DONE]\n\n", "complete"},
		{messagesPath, "data: {\"type\":\"message_stop\"}\n\n", "complete"},
		{chatCompletionsPath, "data: {\"error\":{\"message\":\"private\"}}\n\n", "failed"},
	} {
		body := ": heartbeat\r\n\r\ndata: {\"type\":\"response.output_text.delta\",\"delta\":\"hi\"}\n\n" + tc.end
		c := new(capture)
		ctx, cancel := context.WithCancel(context.Background())
		p := chunks{body: body}
		if tc.want == "canceled" {
			p.cancel = cancel
		}
		h := NewObserved(p, c)
		if tc.path == messagesPath {
			h, _, _ = newGateway(config.Config{UpstreamURL: "https://api.anthropic.com"}, c, "", p)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequestWithContext(ctx, "POST", tc.path, strings.NewReader(`{"model":"demo","stream":true,"input":"ping"}`)))
		cancel()
		e := c.event
		if w.Code != 200 || w.Body.String() != body || e.Known || string(e.StreamEnd) != tc.want || e.Attempts != 1 || e.Wire.Attempts[0].Status != 200 {
			t.Errorf("%s want %s: %+v", tc.path, tc.want, e)
		}
	}
}
