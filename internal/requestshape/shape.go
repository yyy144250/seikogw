// Package requestshape measures JSON structure without retaining message content.
package requestshape

import (
	"encoding/json"

	"github.com/tidwall/gjson"
)

// Shape stores only JSON byte counts. The five buckets partition Total.
type Shape struct{ Total, Instructions, Tools, Messages, Results, Other int }

const MaxBytes = 2 << 20

func Measure(data []byte) *Shape {
	if len(data) > MaxBytes || !json.Valid(data) {
		return nil
	}
	root := gjson.ParseBytes(data)
	if !root.IsObject() {
		return nil
	}
	s := &Shape{Total: len(data)}
	root.ForEach(func(key, v gjson.Result) bool {
		switch key.Str {
		case "instructions", "system":
			s.Instructions += len(v.Raw)
		case "tools":
			s.Tools += len(v.Raw)
		case "messages", "input":
			if !v.IsArray() {
				s.Messages += len(v.Raw)
				return true
			}
			v.ForEach(func(_, item gjson.Result) bool {
				role, kind := item.Get("role").Str, item.Get("type").Str
				n := len(item.Raw)
				switch {
				case role == "developer" || role == "system":
					s.Instructions += n
				case role == "tool" || role == "function" || kind == "function_call_output" || kind == "custom_tool_call_output" || kind == "tool_result":
					s.Results += n
				default:
					// A Messages user turn can mix text and tool_result blocks.
					content := item.Get("content")
					if content.IsArray() {
						content.ForEach(func(_, b gjson.Result) bool {
							if b.Get("type").Str == "tool_result" {
								n -= len(b.Raw)
								s.Results += len(b.Raw)
							}
							return true
						})
					}
					s.Messages += n
				}
				return true
			})
		}
		return true
	})
	s.Other = s.Total - s.Tools - s.Instructions - s.Messages - s.Results
	return s
}
