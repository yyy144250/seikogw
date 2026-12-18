package protocol

import (
	"encoding/json"
	"fmt"
	"io"
)

// Messages 的内容块必须依次关闭。并行工具交错输出时暂存后续工具的参数。
type Stream struct {
	Writer        io.Writer
	Flush         func()
	started, text bool
	index         int
	calls         []Call
	stop          string
	usage         Usage
	err           error
}

// emit 写出一个完整 SSE 事件。空行是事件边界，Flush 让客户端立即收到这一段。
func (s *Stream) emit(kind string, data Object) {
	if s.err != nil {
		return
	}
	data["type"] = kind
	b, _ := json.Marshal(data)
	_, s.err = fmt.Fprintf(s.Writer, "event: %s\ndata: %s\n\n", kind, b)
	if s.err == nil {
		s.Flush()
	}
}

// closeBlock 关闭当前内容块并递增下标。文本块也占一个下标，因此它和工具编号可能不同。
func (s *Stream) closeBlock() {
	s.emit("content_block_stop", Object{"index": s.index})
	s.index++
}

// arguments 发送参数片段。单段可能只有半个字符串，客户端拼接完整后才能解析 JSON。
func (s *Stream) arguments(a string) {
	if a != "" {
		s.emit("content_block_delta", Object{"index": s.index, "delta": Object{"type": "input_json_delta", "partial_json": a}})
	}
}

// tool 先发送工具名称和调用 ID，实际参数由后续 input_json_delta 事件补齐。
func (s *Stream) tool(c Call) {
	s.emit("content_block_start", Object{"index": s.index, "content_block": Object{"type": "tool_use", "id": c.ID, "name": c.Function.Name, "input": Object{}}})
}

// Push 每次消费一个 Chat 增量。首段发 message_start，后续复用当前内容块。
func (s *Stream) Push(c Chunk) error {
	if len(c.Error) > 0 {
		return invalid
	}
	if !s.started {
		s.emit("message_start", Object{"message": c.message()})
		s.started = true
	}
	if c.Usage != nil {
		s.usage = *c.Usage
	}
	// 用量可能单独到达，所以先保存 usage，再判断有没有内容。
	if len(c.Choices) == 0 {
		return s.err
	}
	ch := c.Choices[0]
	if ch.Finish != "" {
		s.stop = reason(ch.Finish)
	}
	if t := ch.Delta.Content; t != "" {
		if len(s.calls) > 0 {
			return invalid
		}
		if !s.text {
			s.emit("content_block_start", Object{"index": s.index, "content_block": Object{"type": "text", "text": ""}})
			s.text = true
		}
		s.emit("content_block_delta", Object{"index": s.index, "delta": Object{"type": "text_delta", "text": t}})
	}
	for _, v := range ch.Delta.Calls {
		if v.Index < 0 || v.Index > len(s.calls) {
			return invalid
		}
		if v.Index == len(s.calls) {
			if v.ID == "" || v.Function.Name == "" {
				return invalid
			}
			if s.text {
				s.closeBlock()
				s.text = false
			}
			// 第一个工具可以边收边发，其余工具等前一个块关闭后再输出。
			if v.Index == 0 {
				s.tool(v)
			}
			meta := v
			meta.Function.Arguments = ""
			s.calls = append(s.calls, meta)
		}
		if v.Index == 0 {
			s.arguments(v.Function.Arguments)
		} else {
			f := &s.calls[v.Index].Function
			if len(f.Arguments)+len(v.Function.Arguments) > 1<<20 {
				return invalid
			}
			f.Arguments += v.Function.Arguments
		}
	}
	return s.err
}

// End 在收到 [DONE] 后按顺序关闭内容块，最后发送停止原因、用量和 message_stop。
func (s *Stream) End() error {
	if !s.started || s.stop == "" {
		return invalid
	}
	if s.text {
		s.closeBlock()
	}
	for i, v := range s.calls {
		if i > 0 {
			s.tool(v)
			s.arguments(v.Function.Arguments)
		}
		s.closeBlock()
	}
	s.emit("message_delta", Object{"delta": Object{"stop_reason": s.stop, "stop_sequence": nil}, "usage": s.usage.counts()})
	s.emit("message_stop", Object{})
	return s.err
}

// Fail 用 SSE 事件报告中途失败，此时 HTTP 响应头可能已经发出。
func (s *Stream) Fail() {
	s.emit("error", Object{"error": Object{"type": "api_error", "message": "upstream stream failed"}})
}
