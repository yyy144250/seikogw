package protocol

// request.go 把 Messages 请求解码并转换成 Chat 请求，保留工具参数的原始 JSON。

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"

	anthropic "github.com/anthropics/anthropic-sdk-go"
	anthropicparam "github.com/anthropics/anthropic-sdk-go/packages/param"
	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/shared"
)

// decodeMessagesRequest 在 HTTP 边界兼容字符串简写，再解码成官方请求类型。
// 原始对象通过 UseNumber 保留数值精度，工具 Input 随后恢复为原始 JSON。
func decodeMessagesRequest(data []byte) (anthropic.MessageNewParams, bool, error) {
	var req anthropic.MessageNewParams
	var raw map[string]any
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if decoder.Decode(&raw) != nil || raw == nil || decoder.Decode(new(any)) != io.EOF {
		return req, false, invalid
	}
	// 明确支持范围，避免接受 SDK 已认识、网关却还无法转换的功能。
	for key := range raw {
		name := strings.ToLower(key)
		switch name {
		case "metadata", "cache_control":
			// 客户端归因和缓存提示不应透传给其他厂商。
			delete(raw, key)
			continue
		case "model", "max_tokens", "system", "stream", "temperature", "top_p", "stop_sequences", "messages", "tools", "tool_choice":
		default:
			return req, false, invalid
		}
		if key != name {
			raw[name] = raw[key]
			delete(raw, key)
		}
	}
	stream, ok := raw["stream"].(bool)
	if raw["stream"] != nil && !ok {
		return req, false, invalid
	}
	delete(raw, "stream") // SDK 用调用方法选择流式，参数类型不包含这个 HTTP 字段。
	if system, exists := raw["system"]; exists {
		blocks, err := normalizeBlocks(system, true)
		if err != nil {
			return req, false, err
		}
		raw["system"] = blocks
	}
	messages, ok := raw["messages"].([]any)
	if !ok || len(messages) == 0 {
		return req, false, invalid
	}
	for _, value := range messages {
		message, ok := value.(map[string]any)
		if !ok {
			return req, false, invalid
		}
		if message["role"] != "user" && message["role"] != "assistant" {
			return req, false, invalid
		}
		blocks, err := normalizeBlocks(message["content"], false)
		if err != nil {
			return req, false, err
		}
		message["content"] = blocks
	}
	canonical, err := json.Marshal(raw)
	if err != nil {
		return req, false, err
	}
	if err = json.Unmarshal(canonical, &req); err != nil || req.Model == "" || req.MaxTokens <= 0 {
		return req, false, invalid
	}
	// SDK 会把工具参数解码成 float64。这里用原始 JSON 覆盖，避免大整数精度丢失。
	for i, message := range req.Messages {
		originals := messages[i].(map[string]any)["content"].([]any)
		for j, block := range message.Content {
			if block.OfToolUse != nil {
				input, _ := json.Marshal(originals[j].(map[string]any)["input"])
				block.OfToolUse.Input = json.RawMessage(input)
			}
		}
	}
	// JSON Schema 也可能含有大整数常量，保留规范化前的数值表示供出站编码。
	if tools, exists := raw["tools"]; exists && tools != nil {
		originals, ok := tools.([]any)
		if !ok || len(originals) != len(req.Tools) {
			return req, false, invalid
		}
		for i, original := range originals {
			tool, ok := original.(map[string]any)
			if !ok || req.Tools[i].OfTool == nil {
				return req, false, invalid
			}
			schema, ok := tool["input_schema"].(map[string]any)
			if !ok {
				return req, false, invalid
			}
			req.Tools[i].OfTool.InputSchema = anthropicparam.Override[anthropic.ToolInputSchemaParam](schema)
		}
	}
	if choice, exists := raw["tool_choice"]; exists && choice != nil && req.ToolChoice.GetType() == nil {
		return req, false, invalid
	}
	return req, stream, nil
}

// normalizeBlocks 将协议允许的字符串简写展开为数组，保留工具参数对象中的 json.Number。
func normalizeBlocks(value any, textOnly bool) ([]any, error) {
	if text, ok := value.(string); ok {
		return []any{map[string]any{"type": "text", "text": text}}, nil
	}
	blocks, ok := value.([]any)
	if !ok || len(blocks) == 0 {
		return nil, invalid
	}
	for _, value := range blocks {
		block, ok := value.(map[string]any)
		if !ok {
			return nil, invalid
		}
		switch block["type"] {
		case "text":
			if _, ok := block["text"].(string); !ok {
				return nil, invalid
			}
		case "tool_use":
			if textOnly {
				return nil, invalid
			}
			if _, ok := block["input"].(map[string]any); !ok {
				return nil, invalid
			}
		case "tool_result":
			if textOnly {
				return nil, invalid
			}
			content, err := normalizeBlocks(block["content"], true)
			if err != nil {
				return nil, err
			}
			block["content"] = content
		default:
			return nil, invalid
		}
	}
	return blocks, nil
}

// MessagesToChat 将官方 Anthropic 请求参数映射到官方 OpenAI Chat 参数，再编码为请求体。
func MessagesToChat(data []byte) ([]byte, error) {
	req, stream, err := decodeMessagesRequest(data)
	if err != nil {
		return nil, err
	}
	out := openai.ChatCompletionNewParams{
		Model:               shared.ChatModel(req.Model),
		MaxCompletionTokens: openai.Int(req.MaxTokens),
	}
	if len(req.System) > 0 {
		texts := make([]string, 0, len(req.System))
		for _, block := range req.System {
			texts = append(texts, block.Text)
		}
		out.Messages = append(out.Messages, openai.SystemMessage(strings.Join(texts, "\n")))
	}
	for _, message := range req.Messages {
		var texts []string
		var calls []openai.ChatCompletionMessageToolCallUnionParam
		for _, block := range message.Content {
			switch {
			case block.OfText != nil:
				texts = append(texts, block.OfText.Text)
			case block.OfToolUse != nil:
				tool := block.OfToolUse
				if message.Role != "assistant" || tool.ID == "" || tool.Name == "" {
					return nil, invalid
				}
				args, err := json.Marshal(tool.Input)
				if err != nil {
					return nil, err
				}
				calls = append(calls, openai.ChatCompletionMessageToolCallUnionParam{
					OfFunction: &openai.ChatCompletionMessageFunctionToolCallParam{
						ID: tool.ID, Function: openai.ChatCompletionMessageFunctionToolCallFunctionParam{Name: tool.Name, Arguments: string(args)},
					},
				})
			case block.OfToolResult != nil:
				result := block.OfToolResult
				// Chat 的 tool 消息不能和普通文本混在同一条里，所以结果必须单独成条。
				if message.Role != "user" || result.ToolUseID == "" || len(texts) > 0 {
					return nil, invalid
				}
				var resultTexts []string
				for _, part := range result.Content {
					if part.OfText == nil {
						return nil, invalid
					}
					resultTexts = append(resultTexts, part.OfText.Text)
				}
				out.Messages = append(out.Messages, openai.ToolMessage(strings.Join(resultTexts, "\n"), result.ToolUseID))
			default:
				return nil, invalid
			}
		}
		if len(texts)+len(calls) > 0 {
			text := strings.Join(texts, "\n")
			if message.Role == "user" {
				out.Messages = append(out.Messages, openai.UserMessage(text))
			} else {
				assistant := openai.AssistantMessage(text)
				assistant.OfAssistant.ToolCalls = calls
				out.Messages = append(out.Messages, assistant)
			}
		}
	}
	if req.Temperature.Valid() {
		out.Temperature = openai.Float(req.Temperature.Value)
	}
	if req.TopP.Valid() {
		out.TopP = openai.Float(req.TopP.Value)
	}
	out.Stop.OfStringArray = req.StopSequences
	for _, tool := range req.Tools {
		if tool.OfTool == nil || tool.OfTool.Name == "" {
			return nil, invalid
		}
		definition := tool.OfTool
		schema, err := json.Marshal(definition.InputSchema)
		if err != nil {
			return nil, err
		}
		var parameters shared.FunctionParameters
		schemaDecoder := json.NewDecoder(bytes.NewReader(schema))
		schemaDecoder.UseNumber()
		if schemaDecoder.Decode(&parameters) != nil || parameters == nil {
			return nil, invalid
		}
		out.Tools = append(out.Tools, openai.ChatCompletionToolUnionParam{OfFunction: &openai.ChatCompletionFunctionToolParam{
			Function: shared.FunctionDefinitionParam{Name: definition.Name, Description: openai.String(definition.Description.Value), Parameters: parameters},
		}})
	}
	if choice := req.ToolChoice.GetType(); choice != nil {
		switch *choice {
		case "auto", "none":
			out.ToolChoice.OfAuto = openai.String(*choice)
		case "any":
			out.ToolChoice.OfAuto = openai.String("required")
		case "tool":
			name := req.ToolChoice.GetName()
			if name == nil || *name == "" {
				return nil, invalid
			}
			out.ToolChoice.OfFunctionToolChoice = &openai.ChatCompletionNamedToolChoiceParam{Function: openai.ChatCompletionNamedToolChoiceFunctionParam{Name: *name}}
		default:
			return nil, invalid
		}
		if disable := req.ToolChoice.GetDisableParallelToolUse(); disable != nil && *disable {
			out.ParallelToolCalls = openai.Bool(false)
		}
	}
	if stream {
		out.StreamOptions.IncludeUsage = openai.Bool(true)
	}
	// stream 是 HTTP 开关，在官方 SDK 参数编码后补回请求体。
	encoded, err := json.Marshal(out)
	if err != nil {
		return nil, err
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &body); err != nil {
		return nil, err
	}
	body["stream"], _ = json.Marshal(stream)
	return json.Marshal(body)
}
