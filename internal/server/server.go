package server

import (
	"encoding/json"
	"net/http"

	"github.com/yyy144250/seikogw/internal/config"
)

// New 注册网关的 HTTP 路由，并返回可交给 HTTP 服务器或测试调用的处理器。
func New(cfg config.Config) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.Handle("POST "+chatCompletionsPath, newChatProxy(cfg))

	mux.Handle("POST "+messagesPath, newMessagesHandler(cfg))
	return mux
}

// writeJSON 用指定的 HTTP 状态码和 JSON 内容类型写入响应。
func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
