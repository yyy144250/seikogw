// Package guard compares controlled request samples. Its unit is compact
// JSON bytes, not tokens, elapsed time or model cost.
package guard

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"

	"github.com/tidwall/gjson"
	"github.com/yyy144250/seikogw/internal/requestshape"
)

type Size struct {
	Instructions int `json:"instructions"`
	Tools        int `json:"tools"`
}
type Report struct {
	Before Size `json:"before"`
	After  Size `json:"after"`
	Growth int  `json:"growthBytes"`
}

func measure(r io.Reader) (Size, string, error) {
	raw, err := io.ReadAll(io.LimitReader(r, requestshape.MaxBytes+1))
	if err != nil || len(raw) > requestshape.MaxBytes {
		return Size{}, "", errors.New("无法读取样例或超过 2 MiB")
	}
	var buf bytes.Buffer
	invalid := errors.New("需要带 model 和 input 或 messages 的 JSON 请求样例")
	if json.Compact(&buf, raw) != nil {
		return Size{}, "", invalid
	}
	root := gjson.ParseBytes(buf.Bytes())
	model, input, messages, tools := root.Get("model"), root.Get("input"), root.Get("messages"), root.Get("tools")
	if model.Str == "" || input.Exists() == messages.Exists() || tools.Exists() && !tools.IsArray() {
		return Size{}, "", invalid
	}
	field := "messages"
	if input.Exists() {
		if !input.IsArray() && input.Type != gjson.String {
			return Size{}, "", invalid
		}
		field = "input"
	} else if !messages.IsArray() {
		return Size{}, "", invalid
	}
	s := requestshape.Measure(buf.Bytes())
	if s == nil {
		return Size{}, "", invalid
	}
	return Size{s.Instructions, s.Tools}, field + ":" + model.Str, nil
}

func Compare(before, after io.Reader) (Report, error) {
	a, k, err := measure(before)
	if err != nil {
		return Report{}, err
	}
	b, j, err := measure(after)
	if err != nil {
		return Report{}, err
	}
	if k != j {
		return Report{}, errors.New("请使用同一模型和相同入口字段的样例")
	}
	return Report{a, b, b.Instructions + b.Tools - a.Instructions - a.Tools}, nil
}
