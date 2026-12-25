package insight

import (
	"strings"
	"testing"

	"github.com/yyy144250/seikogw/internal/trace"
)

func TestSafeProblem(t *testing.T) {
	for _, v := range []struct {
		status      int
		label, want string
	}{
		{200, "HTTP 200 · 上游返回 JSON，未收到事件流", "json_stream"},
		{200, "HTTP 200 · 上游响应体为空", "empty"},
		{200, "HTTP 200 · 上游响应体为空 secret", "unknown_502"},
		{0, "上游域名解析失败", "dns"}, {0, "secret", "unknown_502"},
		{302, "", "redirect"}, {502, "", "upstream"}, {401, "", "auth"}, {429, "", "limit"},
	} {
		e := Event{Status: 502, Failure: v.label, FailureCode: "secret", Attempts: 1, Wire: &trace.Trace{Attempts: []trace.Attempt{{Status: v.status}}}}
		if p := e.Explain(); p == nil || p.Code != v.want || p.UpstreamStatus != v.status || strings.Contains(p.Title+p.Hint, "secret") {
			t.Fatal(v, p)
		}
		e.Status = 499
		if e.Explain() != nil {
			t.Fatal("cancellation")
		}
	}
	e := Event{Status: 502, Attempts: 2, Wire: &trace.Trace{Attempts: []trace.Attempt{{Status: 502}}}}
	if e.Explain().Code != "unknown_502" {
		t.Fatal("incomplete trace")
	}
	e.Attempts = 1
	e.Wire.Truncated = true
	if e.Explain().UpstreamStatus != 0 {
		t.Fatal("truncated trace")
	}
	e.RelayOnly = true
	if e.Explain() != nil {
		t.Fatal("remote outlet")
	}
}
