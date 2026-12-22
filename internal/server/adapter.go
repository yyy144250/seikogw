package server

import (
	"encoding/json"
	"errors"
	"github.com/yyy144250/seikogw/internal/codebuddy"
	"github.com/yyy144250/seikogw/internal/protocol"
	"strings"
)

type bridge int

const (
	native bridge = iota
	messagesBridge
	responsesBridge
	chatFromResponses
)

type plan struct {
	path string
	body []byte
	kind bridge
}

// 选定上游后再构造请求，每次尝试从同一份原文出发，避免别名或协议转换污染备用线路。
func adapt(t *target, path string, data []byte, _ bool) (plan, error) {
	p := plan{path, data, native}
	if t.UpstreamModel != "" {
		var raw map[string]json.RawMessage
		if json.Unmarshal(data, &raw) != nil || raw == nil {
			return p, errors.New("invalid model request")
		}
		raw["model"], _ = json.Marshal(t.UpstreamModel)
		p.body, _ = json.Marshal(raw)
	}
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
	if t.Driver != nil {
		return p, nil
	}
	if !t.ResponsesOnly && path == responsesPath && (t.ChatOnly || codebuddy.Match(t.URL)) {
		p.kind, p.path = responsesBridge, chatCompletionsPath
		var err error
		p.body, err = protocol.ResponsesToChat(p.body)
		return p, err
	}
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
