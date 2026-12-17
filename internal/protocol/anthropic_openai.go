package protocol

import (
	"fmt"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/shared"
)

type TextMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type AnthropicTextRequest struct {
	Model     string        `json:"model"`
	System    string        `json:"system"`
	Messages  []TextMessage `json:"messages"`
	MaxTokens int           `json:"max_tokens"`
}

type anthropicTextBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type anthropicUsage struct {
	InputTokens  int64 `json:"input_tokens"`
	OutputTokens int64 `json:"output_tokens"`
}

type AnthropicTextResponse struct {
	ID           string               `json:"id"`
	Type         string               `json:"type"`
	Role         string               `json:"role"`
	Model        string               `json:"model"`
	Content      []anthropicTextBlock `json:"content"`
	StopReason   string               `json:"stop_reason"`
	StopSequence *string              `json:"stop_sequence"`
	Usage        anthropicUsage       `json:"usage"`
}

// ToOpenAITextRequest 把 Anthropic 纯文本请求转换成 OpenAI Chat Completions 参数。
// 它把顶层系统指令移到消息列表，并保留用户和助手消息的顺序。
func ToOpenAITextRequest(src AnthropicTextRequest) (openai.ChatCompletionNewParams, error) {
	// 每条消息用 SDK 提供的构造函数生成，由 SDK 负责编码为 OpenAI JSON。
	messages := make([]openai.ChatCompletionMessageParamUnion, 0, len(src.Messages)+1)

	// Anthropic 的顶层 system 变成 OpenAI 消息列表里的第一条消息。
	if src.System != "" {
		messages = append(messages, openai.SystemMessage(src.System))
	}

	for _, msg := range src.Messages {
		switch msg.Role {
		case "user":
			messages = append(messages, openai.UserMessage(msg.Content))
		case "assistant":
			messages = append(messages, openai.AssistantMessage(msg.Content))
		default:
			return openai.ChatCompletionNewParams{}, fmt.Errorf("unknown message role: %s", msg.Role)
		}
	}

	return openai.ChatCompletionNewParams{
		// 目前把 mock 模型名直接传过去。真实模型的名称映射可以单独处理。
		Model:    shared.ChatModel(src.Model),
		Messages: messages,

		// SDK 用 openai.Int 显式设置一个可选整数字段。
		MaxCompletionTokens: openai.Int(int64(src.MaxTokens)),
	}, nil
}

// ToAnthropicTextResponse 把 OpenAI 的单条非流式回复转换成 Anthropic 文本响应。
// 它转换结束原因和用量字段，并在缺少用量或结束原因超出支持范围时返回错误。
func ToAnthropicTextResponse(src *openai.ChatCompletion) (AnthropicTextResponse, error) {
	// 先确认只有一条回复，再访问Choices[0]
	if src == nil || len(src.Choices) != 1 {
		return AnthropicTextResponse{}, fmt.Errorf("expected one upstream choice")
	}
	choice := src.Choices[0]

	var stopReason string
	switch choice.FinishReason {
	case "stop":
		stopReason = "end_turn"
	case "length":
		stopReason = "max_tokens"
	default:
		return AnthropicTextResponse{}, fmt.Errorf("unknown finish reason: %s", choice.FinishReason)
	}

	// 检查上游 JSON 确实提供了用量，避免把缺失的字段当成 0。
	if !src.Usage.JSON.PromptTokens.Valid() || !src.Usage.JSON.CompletionTokens.Valid() {
		return AnthropicTextResponse{}, fmt.Errorf("upstream usage is missing")
	}

	return AnthropicTextResponse{
		ID:           src.ID,
		Type:         "message",
		Role:         "assistant",
		Model:        string(src.Model),
		Content:      []anthropicTextBlock{{Type: "text", Text: choice.Message.Content}},
		StopReason:   stopReason,
		StopSequence: nil,
		Usage: anthropicUsage{
			InputTokens:  int64(src.Usage.PromptTokens),
			OutputTokens: int64(src.Usage.CompletionTokens),
		},
	}, nil
}
