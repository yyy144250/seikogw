package server

// usage.go 从 Chat 和 Responses 的完整回复或流式事件中提取累计用量。

import (
	"encoding/json"
	"github.com/yyy144250/seikogw/internal/insight"
	"time"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/responses"
)

// readChat 从官方 Chat 完整回复中记录累计用量和首次有效内容的到达时间。
func (r *record) readChat(c openai.ChatCompletion) {
	if c.JSON.Usage.Valid() {
		r.input, r.output = c.Usage.PromptTokens, c.Usage.CompletionTokens
	}
	if r.first == 0 && len(c.Choices) > 0 {
		message := c.Choices[0].Message
		if message.Content != "" || len(message.ToolCalls) > 0 {
			r.first = time.Since(r.start)
		}
	}
}

// readChunk 从官方 Chat 流式增量中记录累计用量，跳过只含角色的首段。
func (r *record) readChunk(c openai.ChatCompletionChunk) {
	if c.JSON.Usage.Valid() {
		r.input, r.output = c.Usage.PromptTokens, c.Usage.CompletionTokens
	}
	if r.first == 0 && len(c.Choices) > 0 {
		delta := c.Choices[0].Delta
		if delta.Content != "" || len(delta.ToolCalls) > 0 {
			r.first = time.Since(r.start)
		}
	}
}

// readResponsesJSON 使用官方 Responses 类型读取普通响应的累计用量。
func (r *record) readResponsesJSON(data []byte) {
	var response responses.Response
	if json.Unmarshal(data, &response) == nil && response.JSON.Usage.Valid() {
		r.input, r.output = response.Usage.InputTokens, response.Usage.OutputTokens
	}
}

// readResponsesEvent 使用官方 Responses 事件读取完成事件中的累计用量。
func (r *record) readResponsesEvent(data []byte) {
	if r.path != responsesPath {
		return
	}
	r.requested = insight.Requested(r.requested, data)
	var event responses.ResponseStreamEventUnion
	if json.Unmarshal(data, &event) != nil {
		return
	}
	// created 只表示请求已受理，首个非空文本或工具参数增量才算产生输出。
	if r.first == 0 && event.Delta != "" && (event.Type == "response.output_text.delta" || event.Type == "response.function_call_arguments.delta") {
		r.first = time.Since(r.start)
	}
	if event.Response.JSON.Usage.Valid() {
		r.input, r.output = event.Response.Usage.InputTokens, event.Response.Usage.OutputTokens
	}
}
