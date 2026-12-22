package protocol

// functions.go 在 Responses 与 Chat 之间映射函数工具声明和调用结果。

import (
	"encoding/json"
	"github.com/google/uuid"
	"strings"
)

func definitions(r, c Object) error {
	tools, _ := r["tools"].([]any)
	var defs []Object
	for _, v := range tools {
		f, _ := v.(Object)
		if f["type"] != "function" {
			switch f["type"] {
			case "namespace", "web_search", "web_search_preview", "custom", "tool_search", "image_generation":
				if r["tool_choice"] == nil || r["tool_choice"] == "auto" || r["tool_choice"] == "none" {
					continue
				}
			}
			return unsupported
		}
		if str(f, "name") == "" {
			return unsupported
		}
		fn := Object{"name": f["name"]}
		for _, k := range []string{"parameters", "description", "strict"} {
			if f[k] != nil {
				fn[k] = f[k]
			}
		}
		defs = append(defs, Object{"type": "function", "function": fn})
	}
	if len(defs) > 0 {
		c["tools"] = defs
	}
	switch v := r["tool_choice"].(type) {
	case string:
		if len(defs) > 0 {
			c["tool_choice"] = v
		}
	case Object:
		if v["type"] != "function" {
			return unsupported
		}
		c["tool_choice"] = Object{"type": "function", "function": Object{"name": v["name"]}}
	}
	return nil
}
func str(m Object, k string) string { s, _ := m[k].(string); return s }

// Chat 使用 index 关联并行工具的参数碎片。参数拼完且 JSON 合法后才发出可执行的完成事件。
type call struct {
	id   string          // 上游工具调用 ID
	name string          // 函数名
	args strings.Builder // 尚未拼完的参数碎片
}
type calls struct {
	items []*call // 按 index 存放的并行调用
	size  int     // 已累计的参数字节数，防止无限拼接
}

func (c *calls) add(v any) error {
	if v == nil {
		return nil
	}
	list, ok := v.([]any)
	if !ok {
		return unsupported
	}
	for i, entry := range list {
		m, _ := entry.(Object)
		// Chat 并行工具用 index 对齐碎片。没有 index 时按数组位置处理。
		if n, ok := m["index"].(float64); ok {
			i = int(n)
			if float64(i) != n {
				return unsupported
			}
		}
		if i < 0 || i >= 128 {
			return unsupported
		}
		for len(c.items) <= i {
			c.items = append(c.items, &call{})
		}
		a := c.items[i]
		f, _ := m["function"].(Object)
		if id := str(m, "id"); id != "" {
			if a.id != "" && a.id != id {
				return unsupported
			}
			a.id = id
		}
		if name := str(f, "name"); name != "" {
			a.name = name
		}
		part := str(f, "arguments")
		c.size += len(part)
		if c.size > 8<<20 {
			return unsupported
		}
		a.args.WriteString(part)
	}
	return nil
}
func (c *calls) output() ([]Object, error) {
	seen := map[string]bool{}
	var result []Object
	for _, a := range c.items {
		args := a.args.String()
		if a.id == "" || seen[a.id] || a.name == "" || !json.Valid([]byte(args)) || !strings.HasPrefix(strings.TrimSpace(args), "{") {
			return nil, unsupported
		}
		seen[a.id] = true
		result = append(result, Object{"id": "fc_" + uuid.NewString(), "type": "function_call", "call_id": a.id, "name": a.name, "arguments": args, "status": "completed"})
	}
	return result, nil
}
