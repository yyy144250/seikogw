// Package requestshape measures JSON structure without retaining message content.
package requestshape

import (
	"encoding/json"

	"github.com/tidwall/gjson"
)

// Shape stores only JSON byte counts and their classification version.
// Version zero predates native shell and patch output classification.
type Shape struct {
	Total, Instructions, Tools, Messages, Results, Other int
	Version                                              int `json:",omitempty"`
}

const MaxBytes = 2 << 20
const Version = 1

// Valid checks a single recorded measurement, never an aggregate. Subtract
// from a bounded total so malformed historical counts cannot overflow a sum.
func (s *Shape) Valid() bool {
	if s == nil || s.Version < 0 || s.Version > Version || s.Total < 2 || s.Total > MaxBytes {
		return false
	}
	left := s.Total
	for _, size := range [...]int{s.Instructions, s.Tools, s.Messages, s.Results, s.Other} {
		if size < 0 || size > left {
			return false
		}
		left -= size
	}
	return left == 0
}

func resultItem(kind string) bool {
	switch kind {
	case "function_call_output", "custom_tool_call_output", "tool_result",
		"shell_call_output", "local_shell_call_output", "apply_patch_call_output":
		return true
	}
	return false
}

func Measure(data []byte) *Shape {
	if len(data) > MaxBytes || !json.Valid(data) {
		return nil
	}
	root := gjson.ParseBytes(data)
	if !root.IsObject() {
		return nil
	}
	s := &Shape{Total: len(data), Version: Version}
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
				case role == "tool" || role == "function" || resultItem(kind):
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
