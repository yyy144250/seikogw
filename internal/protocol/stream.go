package protocol

// stream.go 把 Chat 流式增量转换成 Anthropic 事件，工具参数要等前一块关闭后再发送。

import (
	"encoding/json"
	"fmt"
	"io"

	anthropic "github.com/anthropics/anthropic-sdk-go"
	"github.com/openai/openai-go/v4"
)

// Stream 是网关自己的转换状态，消息、工具调用和用量使用官方 SDK 类型。
// 同一条回复复用一个 Stream，后续工具的参数等待前面的内容块关闭后再发送。
type Stream struct {
	Writer  io.Writer                                       // 向客户端写出 SSE
	Flush   func()                                          // 每写出一个事件后立即刷新
	started bool                                            // 是否已发送 message_start
	text    bool                                            // 当前是否处于文本块中
	index   int64                                           // 下一个 Anthropic 内容块编号
	calls   []openai.ChatCompletionChunkChoiceDeltaToolCall // 已收集的工具调用。非首个工具先缓冲参数
	stop    anthropic.StopReason                            // 映射后的停止原因
	usage   openai.CompletionUsage                          // 最近一次累计用量
	err     error                                           // 首次写出失败后停止继续发送
}

// emit 将官方 Anthropic 事件编码为 SSE，并在写出成功后立即刷新。
func (s *Stream) emit(kind string, event any) {
	if s.err != nil {
		return
	}
	data, err := marshalEvent(event)
	if err != nil {
		s.err = err
		return
	}
	_, s.err = fmt.Fprintf(s.Writer, "event: %s\ndata: %s\n\n", kind, data)
	if s.err == nil {
		s.Flush()
	}
}

// closeBlock 关闭当前 Anthropic 内容块，并为下一块递增编号。
func (s *Stream) closeBlock() {
	s.emit("content_block_stop", anthropic.ContentBlockStopEvent{Type: "content_block_stop", Index: s.index})
	s.index++
}

// arguments 原样发送参数字符串片段，完整 JSON 由客户端在工具调用结束后拼接。
func (s *Stream) arguments(value string) {
	if value != "" {
		s.emit("content_block_delta", anthropic.ContentBlockDeltaEvent{
			Type: "content_block_delta", Index: s.index,
			Delta: anthropic.RawContentBlockDeltaUnion{Type: "input_json_delta", PartialJSON: value},
		})
	}
}

// tool 用官方事件类型打开工具块，ID 和名称来自 OpenAI 工具增量。
func (s *Stream) tool(call openai.ChatCompletionChunkChoiceDeltaToolCall) {
	s.emit("content_block_start", anthropic.ContentBlockStartEvent{
		Type: "content_block_start", Index: s.index,
		ContentBlock: anthropic.ContentBlockStartEventContentBlockUnion{Type: "tool_use", ID: call.ID, Name: call.Function.Name, Input: json.RawMessage(`{}`)},
	})
}

// Push 消费官方 OpenAI 流式增量，输出对应的 Anthropic 开始、文本和工具事件。
func (s *Stream) Push(chunk openai.ChatCompletionChunk) error {
	if _, exists := chunk.JSON.ExtraFields["error"]; exists {
		return invalid
	}
	if !s.started {
		message := anthropic.Message{ID: chunk.ID, Model: anthropic.Model(chunk.Model), Role: "assistant", Type: "message", Content: []anthropic.ContentBlockUnion{}}
		s.emit("message_start", anthropic.MessageStartEvent{Type: "message_start", Message: message})
		s.started = true
	}
	if chunk.JSON.Usage.Valid() {
		s.usage = chunk.Usage
	}
	if len(chunk.Choices) == 0 {
		return s.err
	}
	choice := chunk.Choices[0]
	if choice.FinishReason != "" {
		s.stop = reason(choice.FinishReason)
	}
	if value := choice.Delta.Content; value != "" {
		if len(s.calls) > 0 {
			return invalid
		}
		if !s.text {
			s.emit("content_block_start", anthropic.ContentBlockStartEvent{
				Type: "content_block_start", Index: s.index,
				ContentBlock: anthropic.ContentBlockStartEventContentBlockUnion{Type: "text", Text: ""},
			})
			s.text = true
		}
		s.emit("content_block_delta", anthropic.ContentBlockDeltaEvent{
			Type: "content_block_delta", Index: s.index,
			Delta: anthropic.RawContentBlockDeltaUnion{Type: "text_delta", Text: value},
		})
	}
	for _, call := range choice.Delta.ToolCalls {
		if call.Index < 0 || call.Index > int64(len(s.calls)) {
			return invalid
		}
		if call.Index == int64(len(s.calls)) {
			if call.ID == "" || call.Function.Name == "" {
				return invalid
			}
			if s.text {
				s.closeBlock()
				s.text = false
			}
			if call.Index == 0 {
				s.tool(call)
			}
			meta := call
			meta.Function.Arguments = ""
			s.calls = append(s.calls, meta)
		}
		// Anthropic 一次只能打开一个内容块。第一个工具边收边发，后续工具先把参数攒齐。
		if call.Index == 0 {
			s.arguments(call.Function.Arguments)
		} else {
			function := &s.calls[call.Index].Function
			if len(function.Arguments)+len(call.Function.Arguments) > 1<<20 {
				return invalid
			}
			function.Arguments += call.Function.Arguments
		}
	}
	return s.err
}

// End 收到 DONE 后关闭内容块，输出累计用量、停止原因和 message_stop。
func (s *Stream) End() error {
	if !s.started || s.stop == "" {
		return invalid
	}
	if s.text {
		s.closeBlock()
	}
	for i, call := range s.calls {
		if i > 0 {
			s.tool(call)
			s.arguments(call.Function.Arguments)
		}
		s.closeBlock()
	}
	s.emit("message_delta", anthropic.MessageDeltaEvent{
		Type: "message_delta", Delta: anthropic.MessageDeltaEventDelta{StopReason: s.stop},
		Usage: anthropic.MessageDeltaUsage{InputTokens: s.usage.PromptTokens, OutputTokens: s.usage.CompletionTokens},
	})
	s.emit("message_stop", anthropic.MessageStopEvent{Type: "message_stop"})
	return s.err
}

// Fail 用官方错误响应类型通知客户端这条 SSE 流异常结束。
func (s *Stream) Fail() {
	s.emit("error", anthropic.ErrorResponse{Type: "error", Error: anthropic.ErrorObjectUnion{Type: "api_error", Message: "upstream stream failed"}})
}

// marshalEvent 补齐 SDK 响应类型中可空的停止字段，避免把 null 编码成空字符串。
func marshalEvent(event any) ([]byte, error) {
	data, err := json.Marshal(event)
	if err != nil {
		return nil, err
	}
	switch value := event.(type) {
	case anthropic.MessageStartEvent:
		message, err := MarshalMessage(value.Message)
		if err != nil {
			return nil, err
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(data, &fields); err != nil {
			return nil, err
		}
		fields["message"] = message
		return json.Marshal(fields)
	case anthropic.MessageDeltaEvent:
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(data, &fields); err != nil {
			return nil, err
		}
		var delta map[string]json.RawMessage
		if err := json.Unmarshal(fields["delta"], &delta); err != nil {
			return nil, err
		}
		if value.Delta.StopSequence == "" {
			delta["stop_sequence"] = json.RawMessage("null")
		}
		fields["delta"], err = json.Marshal(delta)
		if err != nil {
			return nil, err
		}
		return json.Marshal(fields)
	}
	return data, nil
}
