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
