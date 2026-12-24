package server

// messages.go 回传 JSON 或 SSE。原生接口按字节转发，Messages 则逐条转换。

import (
	"bufio"
	"bytes"
	"encoding/json"
	"github.com/openai/openai-go/v4"
	"github.com/tidwall/gjson"
	"github.com/yyy144250/seikogw/internal/protocol"
	"io"
	"net/http"
)

// forwardStream 处理服务端推送事件（SSE）。原生接口按字节转发，Messages 则逐条转换。
// 命名返回值 err 让 defer 在退出时知道是否需要发送流内错误。
func forwardStream(w http.ResponseWriter, body io.Reader, messages bool, rec *record) (err error) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	flush := func() { _ = http.NewResponseController(w).Flush() }
	s := protocol.Stream{Writer: w, Flush: flush}
	defer func() {
		if err != nil && messages {
			s.Fail()
		}
	}()
	reader := bufio.NewReaderSize(body, 64<<10)
	var line []byte
	var event sseEvent
	for {
		// ReadSlice 可能只读到一行的一部分。原生流立即写出，解析时再拼成一整行。
		part, e := reader.ReadSlice('\n')
		if !messages && len(part) > 0 {
			if _, err = w.Write(part); err != nil {
				return err
			}
			flush()
		}
		// 限制单行大小，避免上游一直不发送换行符导致内存持续增长。
		if len(line)+len(part) > 4<<20 {
			return io.ErrShortBuffer
		}
		line = append(line, part...)
		if e == bufio.ErrBufferFull {
			continue
		}
		if e != nil && e != io.EOF {
			return e
		}
		// 读到一行不代表收到一条事件。只有空行才触发 JSON 解析。
		data, ready, parseErr := event.feed(line)
		if parseErr != nil {
			return parseErr
		}
		if ready {
			// An empty read at EOF is not an SSE blank line. Keep the
			// existing metering and conversion behavior for trailing data.
			if e != io.EOF {
				rec.observeEnd(data)
				rec.observe(data)
			} else {
				rec.observeAudit(gjson.ParseBytes(data))
			}
			rec.meter(data)
			if bytes.Equal(bytes.TrimSpace(data), []byte("[DONE]")) {
				if messages {
					return s.End()
				}
			} else if rec.path == responsesPath {
				rec.readResponsesEvent(data)
				if rec.target != nil && rec.target.RequireCompleted {
					rec.terminal(data)
				}
			} else {
				var c openai.ChatCompletionChunk
				if err := json.Unmarshal(data, &c); err == nil {
					rec.readChunk(c)
					if messages {
						if err := s.Push(c); err != nil {
							return err
						}
					}
				} else if messages {
					return err
				}
			}
		}
		line = line[:0]
		if e == io.EOF {
			if messages {
				return io.ErrUnexpectedEOF
			}
			return nil
		}
	}
}

// sseEvent 只暂存当前事件。原生接口已经转发了原始字节，这里拼接数据用于统计或协议转换。
type sseEvent struct {
	data    []byte // 当前事件拼出的 data 字段
	hasData bool   // 是否已经读到至少一行 data
}

// feed 每次接收一行，返回事件内容、是否可解析、读取错误。
// 比如两行分别是 data: {"choices":[ 和 data: ]}，中间补一个换行符后才是完整 JSON。
func (e *sseEvent) feed(line []byte) ([]byte, bool, error) {
	// 同时接受 LF 和 CRLF 两种换行方式。只删除行尾，保留数据中的空格。
	line = bytes.TrimSuffix(line, []byte("\n"))
	line = bytes.TrimSuffix(line, []byte("\r"))
	if len(line) == 0 {
		data, ready := e.data, e.hasData
		*e = sseEvent{} // 下一条事件从空状态开始，不能混入上一段内容。
		return data, ready, nil
	}
	field, value, _ := bytes.Cut(line, []byte(":"))
	if !bytes.Equal(field, []byte("data")) {
		// 上游可能发送冒号开头的心跳注释，或 event、id 等辅助字段。
		return nil, false, nil
	}
	value = bytes.TrimPrefix(value, []byte(" "))
	if e.hasData {
		e.data = append(e.data, '\n')
	}
	// 即使每行都很短，也要限制整个事件，以免上游一直不发送空行。
	if len(e.data)+len(value) > 4<<20 {
		return nil, false, io.ErrShortBuffer
	}
	e.data = append(e.data, value...)
	e.hasData = true
	return nil, false, nil
}
