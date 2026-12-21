package insight

import (
	"encoding/json"
	"regexp"
	"strings"
)

type Tool struct {
	ID, Name, Action, Result string
	Bytes                    int
}

var toolName = regexp.MustCompile(`^[a-zA-Z0-9_.:-]{1,96}$`)

type block struct {
	ID, Name, Role, Type              string
	Call                              string `json:"call_id"`
	Use                               string `json:"tool_use_id"`
	ToolCall                          string `json:"tool_call_id"`
	Content, Input, Output, Arguments json.RawMessage
	Function                          struct {
		Name      string
		Arguments json.RawMessage
	}
	Calls []block `json:"tool_calls"`
}

// 按调用编号配对请求中可见的工具与结果，仅输出摘要，限制单次记录规模。
func Tools(data []byte) []Tool {
	var req struct {
		Messages []block
		Input    json.RawMessage
	}
	if json.Unmarshal(data, &req) != nil {
		return nil
	}
	if len(req.Input) > 0 && req.Input[0] == '[' {
		if json.Unmarshal(req.Input, &req.Messages) != nil {
			return nil
		}
	}
	calls := map[string]Tool{}
	var out []Tool
	add := func(id, name string, args json.RawMessage) {
		if !toolName.MatchString(name) {
			name = "other"
		}
		calls[id] = Tool{ID: Fingerprint(id), Name: name, Action: Fingerprint(name + string(args))}
	}
	finish := func(id string, value json.RawMessage) {
		if id == "" {
			return
		}
		t, ok := calls[id]
		if !ok {
			t = Tool{ID: Fingerprint(id), Name: "unknown"}
		}
		t.Result = Fingerprint(string(value))
		t.Bytes = len(value)
		out = append(out, t)
	}
	visit := func(b block) {
		switch b.Type {
		case "function_call":
			add(b.Call, b.Name, b.Arguments)
		case "function_call_output":
			finish(b.Call, b.Output)
		case "tool_use":
			add(b.ID, b.Name, b.Input)
		case "tool_result":
			finish(b.Use, b.Content)
		}
	}
	for _, b := range req.Messages {
		visit(b)
		for _, tc := range b.Calls {
			add(tc.ID, tc.Function.Name, tc.Function.Arguments)
		}
		if strings.EqualFold(b.Role, "tool") {
			finish(b.ToolCall, b.Content)
		}
		if len(b.Content) > 0 && b.Content[0] == '[' {
			var parts []block
			if json.Unmarshal(b.Content, &parts) == nil {
				for _, p := range parts {
					visit(p)
				}
			}
		}
	}
	if len(out) > 128 {
		return out[len(out)-128:]
	}
	return out
}
