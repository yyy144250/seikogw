package insight

// tools.go 从请求中提取工具名、参数体积和结果摘要，不保存完整文件内容。

import (
	"encoding/json"
	"regexp"
	"strings"
)

type Tool struct {
	Conflict bool   `json:",omitempty"` // 同一编号的工具声明不一致
	ID       string // 工具调用 ID
	Name     string // 工具名
	Action   string // 参数摘要，不是完整参数
	Result   string // 结果摘要，不是完整输出
	Bytes    int    // 参数或结果的原始字节数
}

var toolName = regexp.MustCompile(`^[a-zA-Z0-9_.:-]{1,96}$`)

// DisplayName 也检查旧记录。缺失、占位或冲突的名称不能用于归属工具。
func (t Tool) DisplayName() string {
	if t.Conflict || t.Name == "other" || !toolName.MatchString(t.Name) {
		return "unknown"
	}
	return t.Name
}

// block 同时兼容 Chat、Responses 和 Messages 的工具字段，只用于提取摘要。
type block struct {
	ID        string          // Messages 工具调用 ID
	Name      string          // 工具名
	Role      string          // Chat 消息角色
	Type      string          // 条目类型，例如 function_call、tool_use
	Call      string          `json:"call_id"`      // Responses 工具调用 ID
	Use       string          `json:"tool_use_id"`  // Messages 结果对应的调用 ID
	ToolCall  string          `json:"tool_call_id"` // Chat 结果对应的调用 ID
	Action    json.RawMessage // shell / patch 类调用的参数
	Content   json.RawMessage // 消息正文或工具结果
	Input     json.RawMessage // 自定义工具输入
	Output    json.RawMessage // Responses 工具输出
	Arguments json.RawMessage // 函数参数
	Function  struct {
		Name      string          // Chat 函数名
		Arguments json.RawMessage // Chat 函数参数
	}
	Calls []block `json:"tool_calls"` // Chat 助手消息中的并行工具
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
	// Responses 把历史放在 input 数组里。只有数组才按消息列表解析。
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
		next := Tool{ID: Fingerprint(id), Name: name, Action: Fingerprint(name + string(args))}
		if old, ok := calls[id]; ok && (old.Conflict || old.Name != next.Name || old.Action != next.Action) {
			next.Conflict = true
		}
		calls[id] = next
	}
	finish := func(id string, value json.RawMessage) {
		if id == "" || len(value) == 0 || string(value) == "null" {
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
		case "custom_tool_call":
			add(b.Call, b.Name, b.Input)
		case "local_shell_call", "shell_call", "apply_patch_call":
			add(b.Call, strings.TrimSuffix(b.Type, "_call"), b.Action)
		case "function_call_output", "custom_tool_call_output", "local_shell_call_output", "shell_call_output", "apply_patch_call_output":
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

// Requested 单独记录模型提出的工具，与已经完成的结果分开。
// 最终回复可能重复列出已经逐条报告过的条目，这里按调用 ID 去重。
func Requested(previous []Tool, data []byte) []Tool {
	var e struct {
		Type     string
		Item     block
		Response struct{ Output []block }
	}
	if len(previous) >= 128 || json.Unmarshal(data, &e) != nil {
		return previous
	}
	items := e.Response.Output
	switch e.Type {
	case "response.output_item.done":
		items = []block{e.Item}
	case "response.completed":
	default:
		return previous
	}
	for _, b := range items {
		name := b.Name
		switch b.Type {
		case "function_call", "custom_tool_call":
		case "shell_call", "local_shell_call", "apply_patch_call":
			name = strings.TrimSuffix(b.Type, "_call")
		default:
			continue
		}
		if b.Call == "" {
			continue
		}
		if !toolName.MatchString(name) {
			name = "other"
		}
		id := Fingerprint(b.Call)
		seen := false
		for i, old := range previous {
			if old.ID == id {
				if old.Name != name {
					previous[i].Conflict = true
				}
				seen = true
				break
			}
		}
		if !seen {
			previous = append(previous, Tool{ID: id, Name: name})
		}
		if len(previous) >= 128 {
			break
		}
	}
	return previous
}
