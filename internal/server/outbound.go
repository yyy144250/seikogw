package server

// outbound.go 构造发往上游的请求。客户端凭证不会被复制到出站头。

import (
	"bytes"
	"errors"
	"github.com/yyy144250/seikogw/internal/codebuddy"
	"net/http"
	"strings"
)

// 首次请求和协议回退都重新构造出站头，不复制入站认证。
func outbound(t *target, r *http.Request, p plan, stream bool) (*http.Request, error) {
	path, payload := p.path, p.body
	if t.Driver != nil {
		return t.Driver.Build(r.Context(), path, payload, stream)
	}
	// 路由常量已含 /v1，先去掉配置中可选的同名后缀。
	base := strings.TrimSuffix(strings.TrimRight(t.URL, "/"), "/v1")
	// 沿用入站请求的上下文，客户端断开时，Go 会取消对应的上游请求。
	endpoint := base + path
	if codebuddy.Match(t.URL) {
		if path != chatCompletionsPath || !codebuddy.ChatKey(t.UpstreamKey()) {
			return nil, errors.New("copilotTencent requires Chat Completions and a ck_ API key")
		}
		endpoint = codebuddy.Base + "/chat/completions"
	}
	req, err := http.NewRequestWithContext(r.Context(), "POST", endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, errors.New("invalid upstream URL")
	}
	// 重新构造请求头，避免把客户端的 Bearer 或 X-Api-Key 泄露给上游。
	if codebuddy.Match(t.URL) {
		codebuddy.Identify(req)
	}
	req.Header.Set("Content-Type", "application/json")
	if key := t.UpstreamKey(); key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	if path == messagesPath {
		version := r.Header.Get("Anthropic-Version")
		if version == "" {
			version = "2023-06-01"
		}
		req.Header.Set("Anthropic-Version", version)
		if beta := r.Header.Get("Anthropic-Beta"); beta != "" {
			req.Header.Set("Anthropic-Beta", beta)
		}
		if strings.HasPrefix(endpoint, "https://api.anthropic.com/") {
			req.Header.Del("Authorization")
			req.Header.Set("X-Api-Key", t.UpstreamKey())
		}
	}
	if stream {
		req.Header.Set("Accept", "text/event-stream")
	}
	return req, nil
}
