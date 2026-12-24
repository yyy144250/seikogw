// Package evaluation defines bounded synthetic tasks and local answer checks.
// No client history, tool execution, or model-based grading is involved.
package evaluation

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"reflect"
	"strings"
)

var Incorrect = errors.New("未通过")

type Case struct {
	Prompt, Tool string
	answer       map[string]any
}

var longCases = map[string]int{
	"上下文检索 · 4 千条":  4000,
	"上下文检索 · 16 千条": 16000,
}

func Supported(kind string) bool {
	return kind == "结构化提取" || kind == "上下文检索" || kind == "工具参数" || longCases[kind] != 0
}

// Use the same synthetic records for every provider at a given tier.
func longRetrieval(n int) Case {
	rng := rand.New(rand.NewPCG(1, uint64(n)))
	var b strings.Builder
	b.Grow(n*13 + 256)
	first, middle, last := 3, n/2+12, n-3
	fmt.Fprintf(&b, "只输出 JSON 对象，键为 %05d、%05d、%05d，值为对应记录的六位字符串。不要输出其他字段。\n", first, middle, last)
	answer := map[string]any{}
	for i := range n {
		value := rng.IntN(1000000)
		fmt.Fprintf(&b, "%05d=%06d\n", i, value)
		if i == first || i == middle || i == last {
			answer[fmt.Sprintf("%05d", i)] = fmt.Sprintf("%06d", value)
		}
	}
	return Case{Prompt: b.String(), answer: answer}
}

func New(kind string) (Case, bool) {
	switch kind {
	case "结构化提取":
		return Case{Prompt: `订单 A 已退款 35 元，B 已支付 12 元，C 待支付 9 元，D 已支付 18 元。仅统计已支付订单。只输出 JSON 对象，字段为 ids（按出现顺序的订单编号字符串数组）和 total（数字，单位元）。不要输出其他字段或 Markdown。`, answer: map[string]any{"ids": []any{"B", "D"}, "total": float64(30)}}, true
	case "上下文检索":
		var b strings.Builder
		b.WriteString("只输出 JSON 对象，键为 003、512、997，值为对应记录的六位字符串。不要输出其他字段。\n")
		answer := map[string]any{}
		for i := 0; i < 1000; i++ {
			label := fmt.Sprintf("%03d", i)
			value := fmt.Sprintf("%06d", (i*7297+5317*i*i+38141)%1000000)
			fmt.Fprintf(&b, "%s=%s\n", label, value)
			if i == 3 || i == 512 || i == 997 {
				answer[label] = value
			}
		}
		return Case{Prompt: b.String(), answer: answer}, true
	case "工具参数":
		return Case{Prompt: "请调用一次 reserve，为编号 A17 的商品预留 3 件。", Tool: "reserve", answer: map[string]any{"sku": "A17", "count": float64(3)}}, true
	}
	if n := longCases[kind]; n > 0 {
		return longRetrieval(n), true
	}
	return Case{}, false
}

type object = map[string]any

func (c Case) Request(model string) object {
	b := object{"model": model, "messages": []object{{"role": "user", "content": c.Prompt}}, "max_tokens": 128}
	if c.Tool != "" {
		schema := object{"type": "object", "properties": object{"sku": object{"type": "string"}, "count": object{"type": "integer"}}, "required": []string{"sku", "count"}, "additionalProperties": false}
		b["tools"] = []object{{"type": "function", "function": object{"name": c.Tool, "parameters": schema}}}
		b["tool_choice"] = object{"type": "function", "function": object{"name": c.Tool}}
	}
	return b
}

// Reject duplicate keys and trailing text, even if the final value is correct.
func (c Case) Matches(s string) bool {
	if !json.Valid([]byte(s)) || c.answer == nil {
		return false
	}
	d := json.NewDecoder(strings.NewReader(s))
	if t, _ := d.Token(); t != json.Delim('{') {
		return false
	}
	got := map[string]any{}
	for d.More() {
		k, err := d.Token()
		key, ok := k.(string)
		if err != nil || !ok {
			return false
		}
		if _, dup := got[key]; dup {
			return false
		}
		var v any
		if d.Decode(&v) != nil {
			return false
		}
		got[key] = v
	}
	return reflect.DeepEqual(c.answer, got)
}
