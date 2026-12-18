package server

import (
	"encoding/json"
	"github.com/yyy144250/seikogw/internal/config"
	"net/http"
	"time"
)

const (
	chatCompletionsPath = "/v1/chat/completions"
	messagesPath        = "/v1/messages"
	responsesPath       = "/v1/responses"
)

// gateway 在进程内共享连接池、额度、路由状态和统计信息，避免每次请求重新初始化。
type gateway struct {
	gate   *gate
	pool   *pool
	client http.Client
	stats  metrics
	admin  string
}

// New 创建 HTTP 路由。健康检查不要求凭证，管理接口单独校验网关 Key。
func New(cfg config.Config) http.Handler {
	timeout := time.Duration(cfg.Policy.HeaderTimeoutMS) * time.Millisecond
	if timeout == 0 {
		timeout = 60 * time.Second
	}
	tr := http.DefaultTransport.(*http.Transport).Clone()
	// 只限制等待响应头的时间，避免用统一的总时长截断长时间生成的流。
	tr.ResponseHeaderTimeout = timeout
	g := &gateway{gate: newGate(cfg), pool: newPool(cfg), admin: cfg.GatewayKey, client: http.Client{Transport: tr, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, 200, map[string]string{"status": "ok"}) })
	for _, path := range []string{chatCompletionsPath, messagesPath, responsesPath} {
		mux.HandleFunc("POST "+path, g.handle)
	}
	mux.HandleFunc("GET /metrics", g.observe)
	mux.HandleFunc("GET /dashboard", g.observe)
	return mux
}

// writeJSON 必须先设置响应头，再写状态码。写出状态码后无法修改头部。
func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
