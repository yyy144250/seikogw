package server

// response_bridge.go 把上游 Chat 回复转换成 Responses 客户端需要的 JSON 或事件流。

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/yyy144250/seikogw/internal/protocol"
	"io"
	"net/http"
)

// Chat 的 [DONE] 不下发给 Responses 客户端。结束前缺失任何必要片段都报告失败。
func bridgeStream(w http.ResponseWriter, body io.Reader, rec *record, model string) (err error) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	send := func(v protocol.Object) error {
		b, e := json.Marshal(v)
		if e != nil {
			return e
		}
		rec.readResponsesEvent(b)
		rec.meter(b)
		if _, e = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", v["type"], b); e != nil {
			return e
		}
		return http.NewResponseController(w).Flush()
	}
	s := protocol.ResponseStream{Model: model, Send: send}
	defer func() {
		if err != nil {
			_ = send(protocol.Object{"type": "error", "code": "invalid_chat_stream", "message": "Incomplete or invalid Chat stream"})
		}
	}()
	scan := bufio.NewScanner(body)
	scan.Buffer(make([]byte, 65536), 4<<20)
	var event sseEvent
	for scan.Scan() {
		b, ok, e := event.feed(scan.Bytes())
		if e != nil {
			return e
		}
		if !ok {
			continue
		}
		rec.observeEnd(b)
		if bytes.Equal(bytes.TrimSpace(b), []byte("[DONE]")) {
			return s.End()
		}
		rec.observe(b)
		if e = s.Push(b); e != nil {
			return e
		}
	}
	if scan.Err() != nil {
		return scan.Err()
	}
	return io.ErrUnexpectedEOF
}
func bridgeJSON(w http.ResponseWriter, body io.Reader, rec *record, model string) error {
	b, e := io.ReadAll(io.LimitReader(body, (32<<20)+1))
	if e != nil || len(b) > 32<<20 {
		return io.ErrShortBuffer
	}
	rec.observe(b)
	out, e := protocol.ChatResponse(b, model)
	if e != nil {
		return e
	}
	encoded, e := json.Marshal(out)
	if e != nil {
		return e
	}
	rec.meter(encoded)
	writeJSON(w, rec.status, out)
	return nil
}
