package brief

import (
	"fmt"
	"strings"
	"testing"

	"github.com/yyy144250/seikogw/internal/insight"
)

func TestConnectionAdvice(t *testing.T) {
	base := insight.Event{ID: "base", At: 30000, DurationMS: 500, Status: 502, FailureCode: "connection", Client: "codex-login", Model: "model", Upstream: "target", Provider: -2}
	previous := base
	previous.Status, previous.FailureCode, previous.Generation, previous.StreamEnd = 200, "", insight.GenStop, insight.Completed
	tool := previous
	tool.ID, tool.At, tool.Generation = "tool", 32000, insight.GenTools
	preview := func(more ...insight.Event) Preview {
		var c insight.RequestContext
		if len(more) > 0 {
			c.After = &more[len(more)-1]
		}
		for _, e := range more {
			c.Observe(&base, &e)
		}
		c.Observe(&base, &base)
		for i := range 28 {
			previous.ID, previous.At = fmt.Sprint(i), int64(28000-i*1000)
			c.Observe(&base, &previous)
		}
		b, _ := New("request", Options{Related: true})
		b.Request(base)
		b.Related(&base, c)
		p, err := b.Finish()
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	p := preview(tool)
	if !strings.Contains(p.Summary, "附近 30 次请求") || !strings.Contains(p.Summary, "先不用改") || !strings.Contains(p.Summary, "不要重复") || !strings.Contains(p.Text, "30 次请求") || !strings.Contains(p.Text, "返回工具调用 1 次") || strings.Contains(p.Text, "检查当前网络") || strings.Contains(p.Summary, "已恢复") {
		t.Error("isolated failure", p.Summary)
	}
	failed := base
	failed.ID, failed.At = "second", 35000
	if p := preview(failed, tool); !strings.Contains(p.Summary, "再次") || strings.Contains(p.Summary, "先不用改") {
		t.Error("repeated failure", p.Summary)
	}
	overlap := tool
	overlap.At, overlap.Generation = 30499, insight.GenStop
	other := tool
	other.Provider, other.Generation = 2, insight.GenStop
	if p := preview(overlap, other); !strings.Contains(p.Summary, "还没看到") {
		t.Error("no independent follow-up", p.Summary)
	}
	good := tool
	good.Generation = insight.GenStop
	if p := preview(good); !strings.Contains(p.Summary, "正常回复") {
		t.Error("later reply", p.Summary)
	}
}
