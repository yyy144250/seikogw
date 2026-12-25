package server

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"syscall"
	"testing"

	"github.com/yyy144250/seikogw/internal/brief"
	"github.com/yyy144250/seikogw/internal/config"
)

func TestCodexDiagnosticBrief(t *testing.T) {
	type example struct {
		name   string
		status int
		body   string
		err    error
	}
	seen := map[string]string{}
	for _, v := range []example{
		{"timeout", 0, "", context.DeadlineExceeded},
		{"reset_connection", 0, "", &net.OpError{Op: "read", Err: syscall.ECONNRESET}},
		{"refused_connection", 0, "", &net.OpError{Op: "dial", Err: syscall.ECONNREFUSED}},
		{"early_eof", 0, "", io.ErrUnexpectedEOF},
		{"dns", 0, "", &net.DNSError{IsNotFound: true, Name: "fake.invalid"}},
		{"html", 200, "<html>demo</html>", nil},
		{"empty", 200, "", nil},
		{"502", 502, "error", nil},
	} {
		peer := loginTransport(func(*http.Request) (*http.Response, error) {
			if v.err != nil {
				return nil, v.err
			}
			return &http.Response{StatusCode: v.status, Header: http.Header{"Content-Type": {"text/plain"}}, Body: io.NopCloser(strings.NewReader(v.body))}, nil
		})
		sink := new(capture)
		h, _, _ := newGateway(config.Config{GatewayKey: "demo-key"}, sink, "", peer)
		var b CodexBinding
		b.BindLogin("desktop", "demo", nil, []byte(`{"models":[]}`))
		gw := b.Handler(h, "demo-key")
		r := httptest.NewRequest("POST", CodexLoginPath+"/responses", strings.NewReader(`{"model":"gpt-demo","input":"demo","stream":true}`))
		r.Header.Set(CodexLoginHeader, "desktop")
		r.Header.Set("Authorization", "Bearer fake-login")
		w := httptest.NewRecorder()
		gw.ServeHTTP(w, r)
		e := sink.event
		if w.Code != 502 || e.Status != 502 {
			t.Fatalf("%s status %d / %d", v.name, w.Code, e.Status)
		}
		want := v.name
		if want == "502" {
			want = "upstream"
		}
		if e.FailureCode != want || e.Explain() == nil {
			t.Errorf("wrong code for %s: %q", v.name, e.FailureCode)
		}
		build, _ := brief.New("request", brief.Options{})
		build.Request(e)
		content, err := build.Finish()
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(content.Summary, e.Explain().Title) || !strings.Contains(content.Text, e.Explain().Title) {
			t.Error("missing diagnosis", v.name)
		}
		if prev := seen[content.Text]; prev != "" {
			t.Errorf("%s and %s have identical AI evidence", v.name, prev)
		}
		if strings.Contains(content.Text, "<html>") || strings.Contains(content.Text, "fake.invalid") {
			t.Fatal("raw response or host in brief")
		}
		seen[content.Text] = v.name
	}
}
