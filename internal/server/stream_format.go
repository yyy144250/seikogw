package server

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

// Only the format check has a deadline. A recognized stream can run for the
// lifetime of the client request. HTTP response bodies unblock reads on Close.
func (r *record) probeStream(body io.ReadCloser, contentType string, timeout time.Duration) (io.Reader, bool) {

	timer := time.AfterFunc(timeout, func() {

		body.Close()
	})

	stream, ok := r.inspectStream(body, contentType)
	if !timer.Stop() {
		r.failureStatus = 504
		r.failure = "等待上游首个有效事件超时"
		return nil, false
	}
	return stream, ok
}

// A proxy can strip or replace Content-Type. Replay the inspected prefix only
// after decoding a Responses event. Never forward a login page or raw error.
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
		if len(trimmed) > 0 && trimmed[0] == '<' {
			r.failure = "上游返回网页，请检查网络代理或登录拦截"
			return nil, false
		}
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
					r.failure = "上游返回完整 JSON 响应，缺少流式事件"
				}
			}
			return nil, false
		}
		data, ready, parseErr := event.feed(line)
		if parseErr != nil {
			break
		}
		if ready {
			var first struct{ Type string }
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
		r.failure = "上游响应体为空"
	case contentType == "":
		r.failure = "上游缺少 Content-Type，未识别到事件流"
	default:
		r.failure = "上游响应格式异常，未识别到 Responses 事件流"
	}
	return nil, false
}
