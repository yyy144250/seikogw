package insight

// session.go 从请求头提取会话标识摘要，并按 previous_response_id 串联同一会话。

import (
	"crypto/sha256"
	"fmt"
	"net/http"
)

// 只保留会话标识摘要，不通过时间相近猜测两个独立任务属于同一人。
func Fingerprint(value string) string {
	if value == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(value))
	return fmt.Sprintf("%x", sum[:12])
}

// Session 从已知会话请求头中提取摘要。没有可靠来源时返回空字符串。
func Session(h http.Header) string {
	for _, k := range []string{"X-Seiko-Session", "Session-Id", "Session_id", "X-Claude-Code-Session-Id"} {
		if id := h.Get(k); id != "" {
			return Fingerprint(id)
		}
	}
	return ""
}

// 从旧到新串联 previous_response_id。超出窗口的父记录不猜测归属。
func Link(rows []Event) {
	byResponse := map[string]string{}
	for i := len(rows) - 1; i >= 0; i-- {
		r := &rows[i]
		if r.Session == "" && r.Parent != "" {
			r.Session = byResponse[r.Parent]
			if r.Session == "" {
				r.Session = r.Parent
			}
		}
		if r.Response != "" {
			if r.Session == "" {
				r.Session = r.Response
			}
			byResponse[r.Response] = r.Session
		}
	}
}
