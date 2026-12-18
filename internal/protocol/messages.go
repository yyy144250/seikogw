package protocol

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
)

// Object 用于组装字段随消息类型变化的 JSON 对象。
type Object = map[string]any

// block 是 Messages 的单个内容块。工具调用携带 Input，工具结果通过 ToolID 关联原调用。
type block struct {
	Type, Text, ID, Name string
	Input                Object
	ToolID               string `json:"tool_use_id"`
	Content              json.RawMessage
}

// blocks 把简写字符串和内容块数组统一成列表，后续转换只需处理一种结构。
func blocks(raw json.RawMessage) ([]block, error) {
	var s string
	if len(raw) > 0 && raw[0] == '"' && json.Unmarshal(raw, &s) == nil {
		return []block{{Type: "text", Text: s}}, nil
	}
	var list []block
	if json.Unmarshal(raw, &list) != nil || len(list) == 0 {
		return nil, invalid
	}
	return list, nil
}

var invalid = errors.New("invalid or unsupported Messages content")

// textOnly 用于系统指令和工具结果，遇到无法表示的内容时返回错误，避免静默丢失。
func textOnly(raw json.RawMessage) (string, error) {
	bs, e := blocks(raw)
	if e != nil {
		return "", e
	}
	var parts []string
	for _, b := range bs {
		if b.Type != "text" {
			return "", invalid
		}
		parts = append(parts, b.Text)
	}
	return strings.Join(parts, "\n"), nil
}

// MessagesToChat 将 Anthropic 请求转换为 OpenAI Chat 请求，调用方先校验完整 JSON。
// 系统指令变成首条 system 消息，max_tokens 对应 max_completion_tokens。
func MessagesToChat(data []byte) ([]byte, error) {
	var req struct {
		Model       string
		MaxTokens   int `json:"max_tokens"`
		System      json.RawMessage
		Stream      bool
		Temperature *float64
		TopP        *float64 `json:"top_p"`
		Stop        []string `json:"stop_sequences"`
		Messages    []struct {
			Role    string
			Content json.RawMessage
		}
		Tools []struct {
			Name, Description string
			Schema            Object `json:"input_schema"`
		}
		Choice *struct {
			Type, Name string
			Disable    bool `json:"disable_parallel_tool_use"`
		} `json:"tool_choice"`
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	d.UseNumber()
	if d.Decode(&req) != nil || req.Model == "" || req.MaxTokens <= 0 || len(req.Messages) == 0 {
		return nil, invalid
	}
	var msgs []Object
	if req.System != nil {
		s, e := textOnly(req.System)
		if e != nil {
			return nil, e
		}
		msgs = append(msgs, Object{"role": "system", "content": s})
	}
	for _, m := range req.Messages {
		if m.Role != "user" && m.Role != "assistant" {
			return nil, invalid
		}
		bs, e := blocks(m.Content)
		if e != nil {
			return nil, e
		}
		var parts []string
		var calls []Object
		for _, b := range bs {
			switch b.Type {
			case "text":
				parts = append(parts, b.Text)
			// 助手请求调用工具。Chat 要求 arguments 为 JSON 字符串，因此这里再编码一层。
			case "tool_use":
				if m.Role != "assistant" || b.ID == "" || b.Name == "" || b.Input == nil {
					return nil, invalid
				}
				args, _ := json.Marshal(b.Input)
				calls = append(calls, Object{"type": "function", "id": b.ID, "function": Object{"name": b.Name, "arguments": string(args)}})
			// 用户返回的工具结果在 Chat 中独立成一条 role 为 tool 的消息。
			case "tool_result":
				if m.Role != "user" || b.ToolID == "" || len(parts) > 0 {
					return nil, invalid
				}
				s, e := textOnly(b.Content)
				if e != nil {
					return nil, e
				}
				msgs = append(msgs, Object{"role": "tool", "tool_call_id": b.ToolID, "content": s})
			default:
				return nil, invalid
			}
		}
		if len(parts)+len(calls) > 0 {
			msg := Object{"role": m.Role, "content": strings.Join(parts, "\n")}
			if len(calls) > 0 {
				msg["tool_calls"] = calls
			}
			msgs = append(msgs, msg)
		}
	}
	out := Object{"model": req.Model, "messages": msgs, "max_completion_tokens": req.MaxTokens, "stream": req.Stream}
	if req.Stream {
		// 请求上游在流结束前发送用量统计，最后一段可能没有任何 choices。
		out["stream_options"] = Object{"include_usage": true}
	}
	if req.Temperature != nil {
		out["temperature"] = req.Temperature
	}
	if req.TopP != nil {
		out["top_p"] = req.TopP
	}
	if len(req.Stop) > 0 {
		out["stop"] = req.Stop
	}
	var tools []Object
	for _, t := range req.Tools {
		if t.Name == "" || t.Schema == nil {
			return nil, invalid
		}
		tools = append(tools, Object{"type": "function", "function": Object{"name": t.Name, "description": t.Description, "parameters": t.Schema}})
	}
	if len(tools) > 0 {
		out["tools"] = tools
	}
	if c := req.Choice; c != nil {
		switch c.Type {
		case "auto", "none":
			out["tool_choice"] = c.Type
		case "any":
			out["tool_choice"] = "required"
		case "tool":
			if c.Name == "" {
				return nil, invalid
			}
			out["tool_choice"] = Object{"type": "function", "function": Object{"name": c.Name}}
		default:
			return nil, invalid
		}
		if c.Disable {
			out["parallel_tool_calls"] = false
		}
	}
	return json.Marshal(out)
}

// Usage 同时识别 Chat 的 prompt/completion 和 Responses 的 input/output 字段。
type Usage struct {
	Prompt     int64 `json:"prompt_tokens"`
	Completion int64 `json:"completion_tokens"`
	Input      int64 `json:"input_tokens"`
	Output     int64 `json:"output_tokens"`
}

// Tokens 选取两种命名中可用的计数，同一份用量只记一次。
func (u Usage) Tokens() (int64, int64) {
	return max(0, u.Prompt, u.Input), max(0, u.Completion, u.Output)
}

// counts 输出 Messages 客户端使用的用量字段。
func (u Usage) counts() Object {
	i, o := u.Tokens()
	return Object{"input_tokens": i, "output_tokens": o}
}

// Call 表示一次工具调用。流中同一工具的参数片段用 Index 关联。
type Call struct {
	Index    int
	ID       string
	Function struct{ Name, Arguments string }
}

// Part 同时用于完整消息和流式增量，二者共享文本与工具调用字段。
type Part struct {
	Content string
	Calls   []Call `json:"tool_calls"`
}

// Chunk 只声明转换和统计需要的上游字段。非流式看 Message，流式看 Delta。
type Chunk struct {
	ID, Model string
	Usage     *Usage
	Error     json.RawMessage
	Choices   []struct {
		Message, Delta Part
		Finish         string `json:"finish_reason"`
	}
	Response *struct{ Usage *Usage }
}

// reason 把 Chat 结束原因映射为 Messages 的停止原因。
func reason(s string) string {
	switch s {
	case "tool_calls":
		return "tool_use"
	case "length":
		return "max_tokens"
	default:
		return "end_turn"
	}
}

// message 创建响应骨架，流式开始事件和完整响应共用。
func (c Chunk) message() Object {
	return Object{"id": c.ID, "model": c.Model, "role": "assistant", "type": "message", "content": []Object{}, "stop_reason": nil, "stop_sequence": nil, "usage": Usage{}.counts()}
}

// Reply 读取第一条候选回答，把工具参数从 JSON 字符串还原为对象。
func (c Chunk) Reply() (Object, error) {
	if len(c.Choices) == 0 {
		return nil, invalid
	}
	choice := c.Choices[0]
	m := choice.Message
	var content []Object
	if m.Content != "" || len(m.Calls) == 0 {
		content = append(content, Object{"type": "text", "text": m.Content})
	}
	for _, call := range m.Calls {
		var args Object
		if call.ID == "" || call.Function.Name == "" || json.Unmarshal([]byte(call.Function.Arguments), &args) != nil || args == nil {
			return nil, invalid
		}
		content = append(content, Object{"type": "tool_use", "id": call.ID, "name": call.Function.Name, "input": json.RawMessage(call.Function.Arguments)})
	}
	out := c.message()
	out["content"] = content
	out["stop_reason"] = reason(choice.Finish)
	if c.Usage != nil {
		out["usage"] = c.Usage.counts()
	}
	return out, nil
}
