// Package protocol 在 Chat、Messages 和 Responses 之间转换请求、响应和流式事件。
package protocol

// messages.go 把 Chat 完整回复转换成 Anthropic Messages 格式。

import (
	"bytes"
	"encoding/json"
	"errors"

	anthropic "github.com/anthropics/anthropic-sdk-go"
	"github.com/openai/openai-go/v4"
)

// Object 用于网关的错误及管理响应，模型协议使用两家 SDK 定义的类型。
type Object = map[string]any

var invalid = errors.New("invalid or unsupported Messages content")

// reason 把 OpenAI Chat 的结束原因映射为 Anthropic 停止原因。
func reason(value string) anthropic.StopReason {
	switch value {
	case "tool_calls":
		return "tool_use"
	case "length":
		return "max_tokens"
	default:
		return "end_turn"
	}
}

// MessageFromChat 把官方 OpenAI 完整回复转换为官方 Anthropic Message。
func MessageFromChat(src openai.ChatCompletion) (anthropic.Message, error) {
	if len(src.Choices) == 0 {
		return anthropic.Message{}, invalid
	}
	choice := src.Choices[0]
	result := anthropic.Message{
		ID: src.ID, Model: anthropic.Model(src.Model), Role: "assistant", Type: "message",
		Content: []anthropic.ContentBlockUnion{}, StopReason: reason(choice.FinishReason),
		Usage: anthropic.Usage{InputTokens: src.Usage.PromptTokens, OutputTokens: src.Usage.CompletionTokens},
	}
	if choice.Message.Content != "" || len(choice.Message.ToolCalls) == 0 {
		result.Content = append(result.Content, anthropic.ContentBlockUnion{Type: "text", Text: choice.Message.Content})
	}
	for _, call := range choice.Message.ToolCalls {
		args := bytes.TrimSpace([]byte(call.Function.Arguments))
		if call.ID == "" || call.Function.Name == "" || !json.Valid(args) || len(args) == 0 || args[0] != '{' {
			return anthropic.Message{}, invalid
		}
		result.Content = append(result.Content, anthropic.ContentBlockUnion{
			Type: "tool_use", ID: call.ID, Name: call.Function.Name, Input: json.RawMessage(args),
		})
	}
	return result, nil
}

// MarshalMessage 保留 SDK 类型的字段，并将协议规定可空的停止字段编码成 null。
// SDK 响应对象的 Go string 零值会默认编码成空字符串，HTTP 边界在这里补齐语义。
func MarshalMessage(message anthropic.Message) (json.RawMessage, error) {
	data, err := json.Marshal(message)
	if err != nil {
		return nil, err
	}
	var body map[string]json.RawMessage
	if err = json.Unmarshal(data, &body); err != nil {
		return nil, err
	}
	if message.StopReason == "" {
		body["stop_reason"] = json.RawMessage("null")
	}
	if message.StopSequence == "" {
		body["stop_sequence"] = json.RawMessage("null")
	}
	return json.Marshal(body)
}
