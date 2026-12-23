package protocol

// to_responses.go 把 Chat 请求转换成 Responses，供只接受 Responses 的上游使用。

import (
	"bytes"
	"encoding/json"
	"errors"
)

var incompatible = errors.New("unsupported Chat parameter or content for Responses")

// ChatToResponses 把 Chat 请求转成 Responses。只支持单条文本回复和函数工具。
// subscription 为 true 时，工具会包进 seikogw 命名空间，避免和平台托管工具混在一起。
func ChatToResponses(data []byte, subscription bool) ([]byte, error) {
	var c Object
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if dec.Decode(&c) != nil || str(c, "model") == "" {
		return nil, incompatible
	}
	out := Object{"model": c["model"], "store": false, "stream": true}
	for key, v := range c {
		if v == nil {
			continue
		}
		switch key {
		case "model", "messages", "tools", "stream", "stream_options", "metadata", "user", "store":
		case "parallel_tool_calls":
			out[key] = v
		case "tool_choice":
			if v != "auto" && v != "none" && v != "required" {
				return nil, incompatible
			}
			out[key] = v
		case "n":
			if v != json.Number("1") {
				return nil, incompatible
			}
		case "reasoning_effort":
			out["reasoning"] = Object{"effort": v}
		case "max_completion_tokens", "max_tokens":
			if subscription {
				return nil, errors.New("subscription does not support output token limits")
			}
			if out["max_output_tokens"] != nil {
				return nil, incompatible
			}
			out["max_output_tokens"] = v
		case "temperature", "top_p":
			if subscription {
				return nil, incompatible
			}
			out[key] = v
		default:
			return nil, incompatible
		}
	}
	var input, tools []Object
	messages, _ := c["messages"].([]any)
	for _, raw := range messages {
		m, _ := raw.(Object)
		role := str(m, "role")
		switch role {
		case "system":
			// Responses 用 developer 表示系统指令。
			role = "developer"
		case "developer", "user", "assistant":
		case "tool":
			value, ok := m["content"].(string)
			if !ok || str(m, "tool_call_id") == "" {
				return nil, incompatible
			}
			input = append(input, Object{"type": "function_call_output", "call_id": m["tool_call_id"], "output": value})
			continue
		default:
			return nil, incompatible
		}
		before := len(input)
		if m["content"] != nil {
			text, ok := m["content"].(string)
			if !ok {
				parts, _ := m["content"].([]any)
				if len(parts) == 0 {
					return nil, incompatible
				}
				for _, part := range parts {
					p, _ := part.(Object)
					v, ok := p["text"].(string)
					if !ok || p["type"] != "text" {
						return nil, incompatible
					}
					text += v
				}
			}
			input = append(input, Object{"role": role, "content": text})
		}
		calls, ok := m["tool_calls"].([]any)
		if !ok && m["tool_calls"] != nil {
			return nil, incompatible
		}
		for _, raw := range calls {
			call, _ := raw.(Object)
			f, _ := call["function"].(Object)
			if role != "assistant" || call["type"] != "function" || str(call, "id") == "" || str(f, "name") == "" || !json.Valid([]byte(str(f, "arguments"))) {
				return nil, incompatible
			}
			item := Object{"type": "function_call", "call_id": call["id"], "name": f["name"], "arguments": f["arguments"]}
			if subscription {
				// 订阅接口要求客户端函数带命名空间，否则会被当成平台工具。
				item["namespace"] = "seikogw"
			}
			input = append(input, item)
		}
		if before == len(input) {
			return nil, incompatible
		}
	}
	if len(input) == 0 {
		return nil, incompatible
	}
	out["input"] = input
	defs, ok := c["tools"].([]any)
	if !ok && c["tools"] != nil {
		return nil, incompatible
	}
	for _, v := range defs {
		t, _ := v.(Object)
		f, _ := t["function"].(Object)
		if t["type"] != "function" || str(f, "name") == "" {
			return nil, incompatible
		}
		f["type"] = "function"
		tools = append(tools, f)
	}
	if len(tools) > 0 {
		if subscription {
			// 订阅侧只接受命名空间工具，普通 function 声明要先包一层。
			tools = []Object{{"type": "namespace", "name": "seikogw", "description": "Client functions", "tools": tools}}
		}
		out["tools"] = tools
	}
	return json.Marshal(out)
}
