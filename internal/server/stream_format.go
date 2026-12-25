package server

// stream_format.go 在缺少可靠 Content-Type 时识别 SSE，避免把登录页或错误页当成事件流。

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"mime"
	"strings"
	"time"
)

func eventStreamType(contentType string) bool {
	media, _, err := mime.ParseMediaType(contentType)
	return err == nil && media == "text/event-stream"
}

// probeStream 只给格式探测加超时。识别为事件流后，后续读取跟随客户端请求生命周期。
func (r *record) probeStream(body io.ReadCloser, contentType string, timeout time.Duration) (io.Reader, bool) {

	timer := time.AfterFunc(timeout, func() {

		body.Close()
	})

	stream, ok := r.inspectStream(body, contentType)
	if !timer.Stop() {
		r.failureStatus = 504
		r.failureCode, r.failure = "first_timeout", "等待上游首个有效事件超时"
		return nil, false
	}
	return stream, ok
}

// inspectStream 在代理改写 Content-Type 时识别 Responses 事件流。
// 只有解码出合法事件后才回放已读前缀，登录页或原始错误不会转给客户端。
func (r *record) inspectStream(body io.Reader, contentType string) (io.Reader, bool) {
	const limit = 64 << 10
	var prefix bytes.Buffer
	reader := bufio.NewReader(io.TeeReader(io.LimitReader(body, limit), &prefix))
	var event sseEvent
	for firstLine := true; ; firstLine = false {
		line, err := reader.ReadBytes('\n')
		if firstLine {
			line = bytes.TrimPrefix(line, []byte("\xef\xbb\xbf"))
		}
		trimmed := bytes.TrimSpace(line)
		// 登录页或错误页不是事件流。识别到后立即失败，避免把 HTML 转给客户端。
		if len(trimmed) > 0 && trimmed[0] == '<' {
			r.failureCode, r.failure = "html", "上游返回网页，请检查网络代理或登录拦截"
			return nil, false
		}
		// 有的上游在流式请求下仍返回整段 JSON。这不算事件流。
		if len(trimmed) > 0 && trimmed[0] == '{' {
			r.failure = "上游返回 JSON，未收到事件流"
			var envelope struct {
				Error          json.RawMessage
				Status, Object string
			}
			if json.NewDecoder(io.MultiReader(bytes.NewReader(line), reader)).Decode(&envelope) == nil {
				switch {
				case len(envelope.Error) > 0 && string(envelope.Error) != "null":
					r.terminal(append(append([]byte(`{"type":"error","error":`), envelope.Error...), '}'))
				case envelope.Object == "response" && envelope.Status == "completed":
					r.failureCode, r.failure = "json_stream", "上游返回完整 JSON 响应，缺少流式事件"
				}
			}
			if r.failureStatus == 0 {
				r.failureCode = "json_stream"
			}
			return nil, false
		}
		data, ready, parseErr := event.feed(line)
		if parseErr != nil {
			break
		}
		if ready {
			var first struct{ Type string }
			// 确认是 Responses 事件后，把已经读过的前缀和剩余正文拼回去，避免丢掉首个事件。
			if json.Unmarshal(data, &first) == nil && (strings.HasPrefix(first.Type, "response.") || first.Type == "error") {
				return io.MultiReader(bytes.NewReader(bytes.TrimPrefix(prefix.Bytes(), []byte("\xef\xbb\xbf"))), body), true
			}
			break
		}
		if err != nil {
			break
		}
	}
	switch {
	case prefix.Len() == 0:
		r.failureCode, r.failure = "empty", "上游响应体为空"
	case contentType == "":
		r.failureCode, r.failure = "stream_format", "上游缺少 Content-Type，未识别到事件流"
	default:
		r.failureCode, r.failure = "stream_format", "上游响应格式异常，未识别到 Responses 事件流"
	}
	return nil, false
}
