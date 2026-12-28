package server

// from_responses.go 把上游 Responses 回复转换回 Chat 或 Messages 客户端格式。

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/openai/openai-go/v4"
	"github.com/yyy144250/seikogw/internal/protocol"
)

// responseItem 是 Responses 输出中的一条消息或工具调用。
type responseItem struct {
	Type      string // 条目类型，例如 function_call 或 message
	Name      string // 工具名
	Arguments string // 工具参数 JSON
	Call      string `json:"call_id"` // 工具调用 ID
	Content   []struct {
		Type string // 内容块类型，例如 output_text
		Text string // 文本内容
	}
}

// fromResponses 把上游 Responses 事件流转回 Chat 或 Messages。
// 必须等上游发出完成事件后，才向客户端发送结束原因或 DONE。
func fromResponses(w http.ResponseWriter, body io.Reader, r *record, model string, stream bool) (err error) {
	type obj = protocol.Object
	scan := bufio.NewScanner(body)
	scan.Buffer(make([]byte, 65536), 4<<20)
	var frame sseEvent
	var buf strings.Builder
	var calls []obj
	seen := map[string]bool{}
	id := "chatcmpl-" + fmt.Sprint(r.start.UnixNano())
	messages := r.path == messagesPath
	anthropic := protocol.Stream{Writer: w, Flush: func() { _ = http.NewResponseController(w).Flush() }}
	started := false
	emit := func(delta obj, reason any, usage obj) error {
		if !stream {
			return nil
		}
		if !started {
			w.Header().Set("Content-Type", "text/event-stream")
			w.Header().Set("Cache-Control", "no-cache")
			started = true
			delta["role"] = "assistant"
		}
		chunk := obj{"id": id, "created": r.start.Unix(), "object": "chat.completion.chunk", "model": model, "choices": []obj{{"index": 0, "delta": delta, "finish_reason": reason}}}
		if usage != nil {
			chunk["usage"] = usage
		}
		b, e := json.Marshal(chunk)
		if e != nil {
			return e
		}
		if messages {
			var part openai.ChatCompletionChunk
			if e = json.Unmarshal(b, &part); e != nil {
				return e
			}
			return anthropic.Push(part)
		}
		if _, e = fmt.Fprintf(w, "data: %s\n\n", b); e != nil {
			return e
		}
		return http.NewResponseController(w).Flush()
	}
	defer func() {
		if err != nil {
			if r.failure == "" {
				r.failure = "Responses 转换未完成"
			}
			if !started {
				code := r.failureStatus
				if code == 0 {
					code = 502
				}
				payload := obj{"error": obj{"message": r.failure, "type": "api_error"}}
				if messages {
					payload["type"] = "error"
				}
				writeJSON(w, code, payload)
			} else if messages {
				anthropic.Fail()
			} else {
				fmt.Fprint(w, "data: {\"error\":{\"message\":\"incomplete Responses stream\"}}\n\n")
			}
		}
	}()
	add := func(i responseItem) error {
		if i.Type != "function_call" {
			return nil
		}
		if i.Call == "" || i.Name == "" || !json.Valid([]byte(i.Arguments)) {
			return io.ErrUnexpectedEOF
		}
		// output_item.done 和 completed 都可能带同一条工具调用，重复出现时跳过。
		if seen[i.Call] {
			return nil
		}
		seen[i.Call] = true
		call := obj{"type": "function", "id": i.Call, "function": obj{"name": i.Name, "arguments": i.Arguments}}
		calls = append(calls, call)
		if stream {
			call["index"] = len(calls) - 1
		}
		return emit(obj{"tool_calls": []obj{call}}, nil, nil)
	}
	for scan.Scan() {
		data, ok, e := frame.feed(scan.Bytes())
		if e != nil {
			return e
		}
		if !ok {
			continue
		}
		var v struct {
			Type, Delta string
			Item        responseItem
			Response    struct{ Output []responseItem }
		}
		if json.Unmarshal(data, &v) != nil {
			return io.ErrUnexpectedEOF
		}
		r.observeEnd(data)
		r.observe(data)
		r.meter(data)
		r.readResponsesEvent(data)
		r.terminal(data)
		if r.failureStatus != 0 {
			return io.ErrUnexpectedEOF
		}
		switch v.Type {
		case "response.output_text.delta":
			if buf.Len()+len(v.Delta) > 32<<20 {
				return io.ErrShortBuffer
			}
			buf.WriteString(v.Delta)
			if r.first == 0 {
				r.firstContent()
			}
			if e = emit(obj{"content": v.Delta}, nil, nil); e != nil {
				return e
			}
		case "response.output_item.done":
			if e = add(v.Item); e != nil {
				return e
			}
		case "response.completed":
			// 完成事件里可能再次带上全文和工具。没有增量时用这份完整输出补齐。
			text := buf.String()
			var final string
			for _, item := range v.Response.Output {
				if e = add(item); e != nil {
					return e
				}
				for _, part := range item.Content {
					if part.Type == "output_text" {
						final += part.Text
					}
				}
			}
			if text == "" && final != "" {
				text = final
				if e = emit(obj{"content": text}, nil, nil); e != nil {
					return e
				}
			}
			if text == "" && len(calls) == 0 {
				return io.ErrUnexpectedEOF
			}
			msg := obj{"role": "assistant", "content": text}
			reason := "stop"
			if len(calls) > 0 {
				msg["tool_calls"] = calls
				reason = "tool_calls"
			}
			var usage obj
			if r.known {
				usage = obj{"prompt_tokens": r.input, "completion_tokens": r.output, "total_tokens": r.input + r.output}
				// Preserve explicit zeroes without inventing a cache or reasoning breakdown.
				if r.cacheReported {
					usage["prompt_tokens_details"] = obj{"cached_tokens": r.cached}
				}
				if r.reasoningReported {
					usage["completion_tokens_details"] = obj{"reasoning_tokens": r.reasoning}
				}
			}
			if !stream {
				out := obj{"id": id, "created": r.start.Unix(), "object": "chat.completion", "model": model, "choices": []obj{{"index": 0, "message": msg, "finish_reason": reason}}, "usage": usage}
				if messages {
					raw, e := json.Marshal(out)
					if e != nil {
						return e
					}
					var completion openai.ChatCompletion
					if e = json.Unmarshal(raw, &completion); e != nil {
						return e
					}
					msg, e := protocol.MessageFromChat(completion)
					if e != nil {
						return e
					}
					b, e := protocol.MarshalMessage(msg)
					if e != nil {
						return e
					}
					writeJSON(w, 200, b)
				} else {
					writeJSON(w, 200, out)
				}
				return nil
			}
			if e = emit(obj{}, reason, usage); e != nil {
				return e
			}
			if messages {
				return anthropic.End()
			}
			_, e = fmt.Fprint(w, "data: [DONE]\n\n")
			return e
		}
	}
	return io.ErrUnexpectedEOF
}
