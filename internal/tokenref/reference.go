// Package tokenref provides an offline text-only reference, never a billing count.
package tokenref

import (
	"github.com/tidwall/gjson"
	"github.com/tiktoken-go/tokenizer/codec"
	"sync"
)

var encoder = sync.OnceValue(codec.NewO200kBase)

// Count accepts only plain text with no implicit conversation, tools or schema.
// Bound work on the gateway path. Zero means no comparable sample.
func Count(body []byte) int64 {
	if len(body) > 128<<10 {
		return 0
	}
	root := gjson.ParseBytes(body)
	if !root.IsObject() {
		return 0
	}
	for _, key := range []string{"previous_response_id", "conversation", "prompt", "response_format", "text.format", "functions", "tool_choice", "context_management", "attachments", "modalities"} {
		if root.Get(key).Exists() {
			return 0
		}
	}
	if tools := root.Get("tools"); tools.Exists() && (!tools.IsArray() || tools.Get("#").Int() != 0) {
		return 0
	}
	var parts []string
	add := func(s gjson.Result) bool {
		if s.Type != gjson.String || len(parts) >= 256 {
			return false
		}
		parts = append(parts, s.Str)
		return true
	}
	content := func(v gjson.Result) bool {
		if !v.IsArray() {
			return add(v)
		}
		valid := true
		v.ForEach(func(_, block gjson.Result) bool {
			kind := block.Get("type").Str
			valid = (kind == "text" || kind == "input_text" || kind == "output_text") && add(block.Get("text"))
			return valid
		})
		return valid
	}
	for _, key := range []string{"system", "instructions"} {
		if v := root.Get(key); v.Exists() && !content(v) {
			return 0
		}
	}
	v := root.Get("messages")
	if v.Exists() && root.Get("input").Exists() {
		return 0
	}
	if !v.Exists() {
		v = root.Get("input")
	}
	if v.IsArray() {
		valid := true
		v.ForEach(func(_, m gjson.Result) bool {
			role, kind := m.Get("role").Str, m.Get("type").Str
			valid = (role == "system" || role == "developer" || role == "user" || role == "assistant") && (kind == "" || kind == "message") && !m.Get("tool_calls").Exists() && !m.Get("function_call").Exists() && !m.Get("audio").Exists() && content(m.Get("content"))
			return valid
		})
		if !valid {
			return 0
		}
	} else if !add(v) {
		return 0
	}
	var total int64
	for _, part := range parts {
		n, err := encoder().Count(part)
		if err != nil {
			return 0
		}
		total += int64(n)
	}
	return total
}
