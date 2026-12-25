package brief

import (
	"reflect"
	"strings"
	"testing"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
)

func TestPlainRequestSummary(t *testing.T) {
	for _, tc := range []struct {
		e           insight.Event
		want, avoid string
	}{
		{insight.Event{Status: 200, StreamEnd: insight.Completed, Generation: insight.GenStop, Attempts: 1, Known: true, Input: 175471, Cached: 174235, Output: 49}, "99.3%", "任务完成"},
		{insight.Event{Status: 200, StreamEnd: insight.Completed, Generation: insight.GenStop, Attempts: 1}, "没有重试", "缓存"},
		{insight.Event{Status: 200, StreamEnd: insight.Completed, Generation: insight.GenTools}, "工具调用请求", "正常结束"},
		{insight.Event{Status: 200, StreamEnd: insight.Completed, Generation: insight.GenTruncated}, "长度限制", "正常结束"},
		{insight.Event{Status: 200, StreamEnd: insight.MissingEnd}, "没等到结束标记", "正常结束"},
		{insight.Event{Status: 200, StreamEnd: insight.Incomplete}, "没有正常结束", "正常结束了"},
		{insight.Event{Status: 200}, "旧记录", "正常结束"},
		{insight.Event{Status: 499}, "取消", "请求失败"},
		{insight.Event{Status: 502}, "失败了（HTTP 502）", "正常结束"},
		{insight.Event{Status: 200, StreamEnd: insight.Completed, Generation: insight.GenStop, Known: true, Cached: 11, Input: 10}, "正常结束", "%"},
	} {
		b, _ := New("request", Options{})
		b.Request(tc.e)
		p, err := b.Finish()
		if err != nil || !strings.Contains(p.Summary, tc.want) || strings.Contains(p.Summary, tc.avoid) || strings.Contains(p.Text, "缺失证据") {
			t.Fatal(err, p.Summary, p.Text)
		}
	}
}

func TestQuestionKeepsEvidenceAndBudget(t *testing.T) {
	makePreview := func(q string) Preview {
		b, err := New("session", Options{Question: q})
		if err != nil {
			t.Fatal(err)
		}
		for range 100 {
			b.Group(true, "private", false, metering.Totals{Requests: 3, Known: 2, Input: 5000, Output: 60})
		}
		p, err := b.Finish()
		if err != nil || len(p.Text) > MaxBytes || len(p.JSON) > MaxBytes || p.Omitted == 0 {
			t.Fatal(err, len(p.Text), len(p.JSON), p.Omitted)
		}
		return p
	}
	base := makePreview("")
	_, data, ok := strings.Cut(base.Text, "\n")
	if !ok {
		t.Fatal("missing evidence")
	}
	for _, q := range []string{"我的第一条问题\n另一个细节 [E101]", strings.Repeat("😀", MaxQuestion)} {
		p := makePreview(q)
		if p.Text != q+"\n"+data || strings.Contains(p.JSON, q) {
			t.Fatal("question altered data")
		}
		p.Text = base.Text
		if !reflect.DeepEqual(base, p) {
			t.Fatal("evidence changed")
		}
	}
	if !reflect.DeepEqual(makePreview("  "), base) {
		t.Fatal("blank question")
	}
	for _, q := range []string{strings.Repeat("问", MaxQuestion+1), "abc\x00", "a\u202eb", "\xff"} {
		if _, err := New("request", Options{Question: q}); err == nil {
			t.Fatal("invalid question accepted")
		}
	}
}
