package protocol

// response_stream.go 把 Chat 流式结果组装成 Responses 事件，收到结束标记后才提交完成。

import (
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"strings"
	"time"
)

// 每条流持有独立状态。只在收到结束标记后提交完成事件。
type ResponseStream struct {
	tools   calls              // 正在拼接的函数调用
	Model   string             // 回传给客户端的模型名
	Send    func(Object) error // 写出一条 Responses 事件
	id      string             // 本次响应 ID
	msg     string             // 文本消息项 ID
	reason  string             // Chat 结束原因
	seq     int                // 事件序号
	started bool               // 是否已发送 response.created
	ended   bool               // 是否已提交完成事件
	text    strings.Builder    // 累计文本
	usage   Object             // 转换后的用量
	created int64              // 响应创建时间，Unix 秒
	err     error              // 首次发送失败
}

func (s *ResponseStream) emit(kind string, v Object) {
	if s.err != nil {
		return
	}
	v["type"] = kind
	v["sequence_number"] = s.seq
	s.seq++
	s.err = s.Send(v)
}
func (s *ResponseStream) envelope(status string, output []Object) Object {
	return Object{"object": "response", "id": s.id, "created_at": s.created, "model": s.Model, "status": status, "output": output, "usage": s.usage}
}
func (s *ResponseStream) start() {
	if s.started {
		return
	}
	s.started = true
	s.created = time.Now().Unix()
	s.id = responseID()
	s.emit("response.created", Object{"response": s.envelope("in_progress", []Object{})})
}

// Push 消费一段 Chat 增量，并按需发出 Responses 事件。
func (s *ResponseStream) Push(b []byte) error {
	if s.ended {
		return errors.New("stream closed")
	}
	var c struct {
		Choices []struct {
			Delta  Object
			Reason string `json:"finish_reason"`
		}
		Usage Object
		Error any
	}
	if json.Unmarshal(b, &c) != nil || c.Error != nil || len(c.Choices) > 1 {
		return errors.New("invalid Chat chunk")
	}
	s.start()
	if u := usageOf(c.Usage); u != nil {
		s.usage = u
	}
	if len(c.Choices) == 0 {
		return s.err
	}
	ch := c.Choices[0]
	if ch.Reason != "" {
		s.reason = ch.Reason
	}
	if s.tools.add(ch.Delta["tool_calls"]) != nil {
		return invalid
	}
	if text, _ := ch.Delta["content"].(string); text != "" {
		if s.msg == "" {
			s.msg = "msg_" + uuid.NewString()
			item := message(s.msg, "", "in_progress")
			item["content"] = []any{}
			s.emit("response.output_item.added", Object{"output_index": 0, "item": item})
			s.emit("response.content_part.added", Object{"output_index": 0, "content_index": 0, "item_id": s.msg, "part": Object{"type": "output_text", "text": "", "annotations": []any{}}})
		}
		if s.text.Len()+len(text) > 32<<20 {
			return errors.New("output too large")
		}
		s.text.WriteString(text)
		s.emit("response.output_text.delta", Object{"item_id": s.msg, "output_index": 0, "content_index": 0, "delta": text})
	}
	return s.err
}

// End 在上游正常结束后补齐 Responses 完成事件。
func (s *ResponseStream) End() error {
	if s.ended || (s.reason != "stop" && s.reason != "tool_calls") || (s.msg == "" && len(s.tools.items) == 0) {
		return errors.New("incomplete Chat stream")
	}
	s.ended = true
	tools, err := s.tools.output()
	if err != nil {
		return err
	}
	var output []Object
	if s.msg != "" {
		text := s.text.String()
		item := message(s.msg, text, "completed")
		s.emit("response.output_text.done", Object{"item_id": s.msg, "output_index": 0, "content_index": 0, "text": text})
		s.emit("response.content_part.done", Object{"item_id": s.msg, "output_index": 0, "content_index": 0, "part": item["content"].([]Object)[0]})
		s.emit("response.output_item.done", Object{"output_index": 0, "item": item})
		output = append(output, item)
	}
	for _, v := range tools {
		i := len(output)
		s.emit("response.output_item.added", Object{"output_index": i, "item": Object{"id": v["id"], "call_id": v["call_id"], "type": "function_call", "name": v["name"], "arguments": "", "status": "in_progress"}})
		s.emit("response.function_call_arguments.delta", Object{"output_index": i, "item_id": v["id"], "delta": v["arguments"]})
		s.emit("response.function_call_arguments.done", Object{"output_index": i, "item_id": v["id"], "arguments": v["arguments"], "name": v["name"]})
		s.emit("response.output_item.done", Object{"output_index": i, "item": v})
		output = append(output, v)
	}
	s.emit("response.completed", Object{"response": s.envelope("completed", output)})
	return s.err
}
