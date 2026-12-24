package evaluation

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCases(t *testing.T) {
	for _, kind := range []string{"工具参数", "上下文检索", "结构化提取"} {
		c, ok := New(kind)
		b, _ := json.Marshal(c.answer)
		if !ok || !c.Matches(string(b)) || c.Matches(string(b)+" extra") || c.Matches("{}") {
			t.Fatal(kind)
		}
		if kind == "上下文检索" {
			for k, v := range c.answer {
				if !strings.Contains(c.Prompt, k+"="+v.(string)) {
					t.Fatal(k)
				}
			}
			if len(c.Prompt) > 12000 || len(c.answer) != 3 {
				t.Fatal("unexpected case size")
			}
		}
	}
	c, _ := New("工具参数")
	for _, v := range []string{`{"count":"3","sku":"A17"}`, `{"count":4,"count":3,"sku":"A17"}`, `{"sku":"A17","count":3,"extra":1}`} {
		if c.Matches(v) {
			t.Fatal(v)
		}
	}
}

func TestLongRetrieval(t *testing.T) {
	for kind, n := range map[string]int{"上下文检索 · 4 千条": 4000, "上下文检索 · 16 千条": 16000} {
		c, ok := New(kind)
		again, _ := New(kind)
		if !ok || !Supported(kind) || c.Prompt != again.Prompt || len(c.Prompt) > 13*n+256 || c.Request("demo")["max_tokens"] != 128 {
			t.Fatal(kind)
		}
		lines := strings.Split(strings.TrimSpace(c.Prompt), "\n")
		if len(lines) != n+1 {
			t.Fatal("unexpected size", len(lines))
		}
		answer := map[string]string{}
		for _, i := range []int{3, n/2 + 12, n - 3} {
			k, v, ok := strings.Cut(lines[i+1], "=")
			if !ok || !strings.Contains(lines[0], k) || len(k) != 5 || len(v) != 6 {
				t.Fatal("missing target", i)
			}
			answer[k] = v
		}
		data, _ := json.Marshal(answer)
		if !c.Matches(string(data)) || c.Matches("{}") {
			t.Fatal("unexpected verdict")
		}
	}
	if _, ok := New("上下文检索 · 99 千条"); ok || Supported("上下文检索 · 99 千条") {
		t.Fatal("unexpected tier")
	}
}
