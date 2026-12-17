package server

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/yyy144250/seikogw/internal/config"
	"github.com/yyy144250/seikogw/internal/protocol"
	"github.com/yyy144250/seikogw/internal/provider"
)

const messagesPath = "/v1/messages"

// newMessageHandler 创建 Messages 入口的处理器，负责鉴权、校验并转换非流式文本请求。
func newMessagesHandler(cfg config.Config) http.Handler {
	client, configErr := provider.NewOpenAIClient(cfg.UpstreamURL, cfg.UpstreamKey)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !validGatewayKey(r, cfg.GatewayKey) {
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeMessagesError(w, http.StatusUnauthorized, "authentication_error", "invalid gateway API key")
			return
		}

		// 嵌入已有的文本请求类型，再读取 HTTP 入口关心的 stream 字段。
		var req struct {
			protocol.AnthropicTextRequest
			Stream bool `json:"stream"`
		}

		decoder := json.NewDecoder(r.Body)           // 创建解码器，指定数据来自请求体
		decoder.DisallowUnknownFields()              // 设置规则：遇到结构体里没有的字段就报错
		if err := decoder.Decode(&req); err != nil { // 读取 JSON，把解析结果填进 req
			writeMessagesError(w, http.StatusBadRequest, "invalid_request_error", err.Error())
			return
		}

		if err := decoder.Decode(&struct{}{}); err != io.EOF {
			writeMessagesError(w, http.StatusBadRequest, "invalid_request_error", "expected one JSON object")
			return
		}

		if req.Stream || req.Model == "" || len(req.Messages) == 0 || req.MaxTokens <= 0 {
			writeMessagesError(w, http.StatusBadRequest, "invalid_request_error",
				"provide model, messages and positive max_tokens with stream disabled")
			return
		}

		params, err := protocol.ToOpenAITextRequest(req.AnthropicTextRequest)
		if err != nil {
			writeMessagesError(w, http.StatusBadRequest, "invalid_request_error", err.Error())
			return
		}

		if configErr != nil {
			writeMessagesError(w, http.StatusServiceUnavailable, "api_error", "upstream is not configured")
			return
		}

		// 沿用 M0 的取消链路：客户端断开时，SDK 的上游请求也能取消。
		completion, err := client.Chat.Completions.New(r.Context(), params)
		if err != nil {
			writeMessagesError(w, http.StatusBadGateway, "api_error", "upstream request failed")
			return
		}

		reply, err := protocol.ToAnthropicTextResponse(completion)
		if err != nil {
			writeMessagesError(w, http.StatusBadGateway, "api_error", "unsupported upstream response")
			return
		}

		writeJSON(w, http.StatusOK, reply)
	})

}

// writeMessagesError 写入 Messages 入口的 HTTP 状态码、错误类型和说明。
func writeMessagesError(w http.ResponseWriter, status int, kind, message string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]string{
			"type":    kind,
			"message": message,
		},
	})
}
