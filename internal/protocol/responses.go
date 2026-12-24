package protocol

// responses.go 把 Responses 请求转换成 Chat。无法还原的服务端历史会直接拒绝。

import (
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"strings"
)

var unsupported = errors.New("unsupported Responses input: send full text history and function tools")

func textOf(v any) (string, error) {
	if s, ok := v.(string); ok {
		return s, nil
	}
	parts, ok := v.([]any)
	if !ok {
		return "", unsupported
	}
	var b strings.Builder
	for _, part := range parts {
		p, _ := part.(Object)
		s, ok := p["text"].(string)
		if !ok || p["type"] != "input_text" && p["type"] != "output_text" && p["type"] != "text" {
			return "", unsupported
		}
		b.WriteString(s)
	}
	return b.String(), nil
}

// ResponsesToChat 只转换当前请求，自包含历史由客户端提供。
func ResponsesToChat(data []byte) ([]byte, error) {
	var r Object
	if json.Unmarshal(data, &r) != nil || r["previous_response_id"] != nil || r["conversation"] != nil {
		return nil, unsupported
	}
	c := Object{"model": r["model"]}
	// 只映射显式档位。由目标模型判断是否支持，拒绝后不删字段重发。
	if raw := r["reasoning"]; raw != nil {
		reasoning, ok := raw.(Object)
		if !ok {
			return nil, unsupported
		}
		if v := reasoning["effort"]; v != nil {
			effort, ok := v.(string)
			if !ok || strings.TrimSpace(effort) == "" {
				return nil, unsupported
			}
			c["reasoning_effort"] = effort
		}
	}
	for _, k := range []string{"stream", "temperature", "top_p", "parallel_tool_calls"} {
		if v := r[k]; v != nil {
			c[k] = v
		}
	}
	if c["stream"] == true {
		c["stream_options"] = Object{"include_usage": true}
	}
	if n := r["max_output_tokens"]; n != nil {
		c["max_tokens"] = n
	}
	var msgs []Object
	if s, ok := r["instructions"].(string); ok && s != "" {
		msgs = append(msgs, Object{"role": "system", "content": s})
	}
	items, ok := r["input"].([]any)
	if !ok {
		if s, ok := r["input"].(string); ok {
			items = []any{Object{"role": "user", "content": s}}
		}
	}
	if len(items) == 0 {
		return nil, unsupported
	}
	// pending 记录尚未收到结果的工具调用。并行调用要先收齐，再按 Chat 的 assistant + tool 顺序写出。
	pending := map[string]bool{}
	var group []Object
	for _, v := range items {
		m, _ := v.(Object)
		id := str(m, "call_id")
		switch m["type"] {
		case "reasoning":
			continue
		case "function_call":
			if id == "" || pending[id] || str(m, "name") == "" || !json.Valid([]byte(str(m, "arguments"))) {
				return nil, unsupported
			}
			pending[id] = true
			group = append(group, Object{"id": id, "type": "function", "function": Object{"name": m["name"], "arguments": m["arguments"]}})
			continue
		case "function_call_output":
			if !pending[id] {
				return nil, unsupported
			}
			if len(group) > 0 {
				msgs = append(msgs, Object{"role": "assistant", "tool_calls": group})
				group = nil
			}
			result, e := textOf(m["output"])
			if e != nil {
				return nil, e
			}
			msgs = append(msgs, Object{"role": "tool", "tool_call_id": id, "content": result})
			delete(pending, id)
			continue
		}
		// 普通消息不能插在尚未配对的工具调用中间。
		if len(pending) != 0 {
			return nil, unsupported
		}
		role, _ := m["role"].(string)
		if role == "developer" {
			role = "system"
		}
		if role != "system" && role != "user" && role != "assistant" {
			return nil, unsupported
		}
		s, e := textOf(m["content"])
		if e != nil {
			return nil, e
		}
		msgs = append(msgs, Object{"role": role, "content": s})
	}
	if len(pending) > 0 || len(msgs) == 0 {
		return nil, unsupported
	}
	c["messages"] = msgs
	if definitions(r, c) != nil {
		return nil, unsupported
	}
	return json.Marshal(c)
}
func responseID() string { return "resp_" + uuid.NewString() }
func message(id, text, status string) Object {
	return Object{"type": "message", "role": "assistant", "status": status, "id": id, "content": []Object{{"type": "output_text", "text": text, "annotations": []any{}}}}
}
func usageOf(u Object) Object {
	a, ok := u["prompt_tokens"].(float64)
	b, ok2 := u["completion_tokens"].(float64)
	if !ok || !ok2 {
		return nil
	}
	return Object{"input_tokens": a, "output_tokens": b, "total_tokens": a + b, "input_tokens_details": u["prompt_tokens_details"], "output_tokens_details": u["completion_tokens_details"]}
}

// ChatResponse 把 Chat 完整回复转换成 Responses 对象。
func ChatResponse(data []byte, model string) (Object, error) {
	var r struct {
		Choices []struct {
			Message Object
			Reason  string `json:"finish_reason"`
		}
		Usage Object
	}
	if json.Unmarshal(data, &r) != nil || len(r.Choices) != 1 {
		return nil, invalid
	}
	if reason := r.Choices[0].Reason; reason != "" && reason != "stop" && reason != "tool_calls" {
		return nil, unsupported
	}
	m := r.Choices[0].Message
	s, ok := m["content"].(string)
	var parts calls
	if parts.add(m["tool_calls"]) != nil {
		return nil, unsupported
	}
	output, err := parts.output()
	if err != nil || !ok && len(output) == 0 {
		return nil, unsupported
	}
	if s != "" || len(output) == 0 {
		output = append([]Object{message("msg_"+uuid.NewString(), s, "completed")}, output...)
	}
	return Object{"object": "response", "id": responseID(), "model": model, "status": "completed", "output": output, "usage": usageOf(r.Usage)}, nil
}
