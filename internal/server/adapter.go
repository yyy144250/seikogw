package server

// adapter.go 在选定上游后改写模型名，并决定原生转发还是协议转换。

import (
	"encoding/json"
	"errors"
	"github.com/yyy144250/seikogw/internal/codebuddy"
	"github.com/yyy144250/seikogw/internal/protocol"
	"strings"
)

// bridge 表示这次尝试采用的协议转换方向。
type bridge int

const (
	native            bridge = iota // 按客户端入口原样转发
	messagesBridge                  // Messages 转 Chat，回传时再转回 Messages
	responsesBridge                 // Responses 转 Chat，回传时再转回 Responses
	chatFromResponses               // Chat 或 Messages 转 Responses，回传时再转回
)

// plan 是选定上游后构造出的出站请求。
type plan struct {
	path string // 实际请求上游的路径
	body []byte // 可能已改写模型名或完成协议转换的请求体
	kind bridge // 回传时需要的转换方向
}

// 选定上游后再构造请求，每次尝试从同一份原文出发，避免别名或协议转换污染备用线路。
func adapt(t *target, path string, data []byte, _ bool) (plan, error) {
	p := plan{path, data, native}
	// 先改写模型名，后续转换都基于这份已替换的请求体。
	if t.UpstreamModel != "" {
		var raw map[string]json.RawMessage
		if json.Unmarshal(data, &raw) != nil || raw == nil {
			return p, errors.New("invalid model request")
		}
		raw["model"], _ = json.Marshal(t.UpstreamModel)
		p.body, _ = json.Marshal(raw)
	}
	// 上游只接受 Responses 时，Chat 和 Messages 都先转成 Responses。
	if t.ResponsesOnly && path == messagesPath {
		chat, err := protocol.MessagesToChat(p.body)
		if err != nil {
			return p, err
		}
		b, err := protocol.ChatToResponses(chat, t.Driver != nil)
		return plan{responsesPath, b, chatFromResponses}, err
	}
	if t.ResponsesOnly && path == chatCompletionsPath {
		b, err := protocol.ChatToResponses(p.body, t.Driver != nil)
		return plan{responsesPath, b, chatFromResponses}, err
	}
	// 订阅驱动自己构造出站请求，这里不再做协议转换。
	if t.Driver != nil {
		return p, nil
	}
	// 只支持 Chat 的兼容上游，或 CodeBuddy，要把 Responses 转成 Chat。
	if !t.ResponsesOnly && path == responsesPath && (t.ChatOnly || codebuddy.Match(t.URL)) {
		p.kind, p.path = responsesBridge, chatCompletionsPath
		var err error
		p.body, err = protocol.ResponsesToChat(p.body)
		return p, err
	}
	// Anthropic 官方和 TokenLink 可以原生转发 Messages。其余上游改走 Chat。
	if path == messagesPath && !t.ChatOnly && nativeMessages(t.URL) {
		return p, nil
	}
	if path == messagesPath {
		p.path, p.kind = chatCompletionsPath, messagesBridge
		var err error
		p.body, err = protocol.MessagesToChat(p.body)
		return p, err
	}
	return p, nil
}

func nativeMessages(url string) bool {
	switch strings.TrimSuffix(strings.TrimRight(url, "/"), "/v1") {
	case "https://api.anthropic.com", "https://tokenlink.woa.com/openapi":
		return true
	}
	return false
}
