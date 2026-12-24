// Package server 实现本机 HTTP 网关：鉴权、选路、协议适配、转发和用量统计。
package server

// server.go 创建共享网关状态，并注册健康检查、三个模型入口和观测接口。

import (
	"encoding/json"
	"github.com/yyy144250/seikogw/internal/config"
	"github.com/yyy144250/seikogw/internal/insight"
	"net/http"
	"sync/atomic"
	"time"
)

const (
	chatCompletionsPath = "/v1/chat/completions"
	messagesPath        = "/v1/messages"
	responsesPath       = "/v1/responses"
)

// gateway 保存由这组路由共享的运行状态，由 New 创建一次，随后供各个请求复用。
type gateway struct {
	clientName string
	sink       insight.Sink
	gate       *gate                // 校验客户端 Key，并记录各客户端的限流与额度状态。
	pool       atomic.Pointer[pool] // 保存上游列表以及选路、失败和冷却状态。
	client     http.Client          // 向上游发 HTTP 请求，复用底层 Transport 的连接池。
	stats      metrics              // 累加本次运行期间的请求数、用量和延迟等指标。
	admin      string               // /metrics 和 /dashboard 使用的网关管理 Key。
}

// New 在启动时组装网关并注册路由。返回的 Handler 由 main 交给 http.Server，
// 等 ListenAndServe 开始监听后，收到的每个请求才会交给这个 Handler。
func New(cfg config.Config) http.Handler {
	h, _ := NewReloadable(cfg)
	return h
}

// NewReloadable 返回只更新上游池的函数，保留网关鉴权、额度、HTTP 连接与累计指标。
func NewReloadable(cfg config.Config) (http.Handler, func(config.Config)) {
	h, replace, _ := NewMonitored(cfg)
	return h, replace
}

// NewMonitored 让本地界面直接读取聚合指标，无须向网页暴露管理密钥。
func NewMonitored(cfg config.Config) (http.Handler, func(config.Config), func() Summary) {
	return NewTracked(cfg, nil)
}

// NewTracked 创建可热替换上游池的网关，并把用量事件交给 sink。sink 为空时只保留进程内统计。
func NewTracked(cfg config.Config, sink insight.Sink) (http.Handler, func(config.Config), func() Summary) {
	return NewTrackedFor(cfg, sink, "")
}

// Name comes from a desktop grant, never from an untrusted HTTP header.
func NewTrackedFor(cfg config.Config, sink insight.Sink, name string) (http.Handler, func(config.Config), func() Summary) {
	return newGateway(cfg, sink, name, nil)
}

// NewIsolated runs the normal adapter against an in-process diagnostic peer.
// No desktop state, listener, credentials or external endpoints are configured.
func NewIsolated(peer http.RoundTripper) http.Handler {
	return NewObserved(peer, nil)
}

// NewObserved is the in-process diagnostic gateway with an optional evidence sink.
func NewObserved(peer http.RoundTripper, sink insight.Sink) http.Handler {
	if peer == nil {
		panic("missing diagnostic transport")
	}
	h, _, _ := newGateway(config.Config{UpstreamURL: "http://diagnostic.invalid"}, sink, "", peer)
	return h
}

func newGateway(cfg config.Config, sink insight.Sink, name string, peer http.RoundTripper) (http.Handler, func(config.Config), func() Summary) {
	// 配置里的值是毫秒，乘以 time.Millisecond 后才是 Go 使用的时间长度。
	// 例如配置为 1500，实际等待时间就是 1.5 秒。填 0 或省略时使用默认值。
	timeout := time.Duration(cfg.Policy.HeaderTimeoutMS) * time.Millisecond
	if timeout == 0 {
		timeout = 60 * time.Second
	}

	// 克隆标准库的默认 Transport，让这个网关有自己的连接配置和连接池。
	isolated := peer != nil
	if !isolated {
		tr := http.DefaultTransport.(*http.Transport).Clone()
		// 请求发完后，限制等待上游响应头的时间。开始读响应体后，
		// 这个计时结束，生成时间较长的 SSE 流可以继续回传。
		tr.ResponseHeaderTimeout = timeout
		peer = tr
	}

	// 在启动时准备鉴权、上游选择和 HTTP 客户端。stats 从零开始累计。
	g := &gateway{clientName: name, sink: sink,
		gate:  newGate(cfg),
		stats: metrics{quiet: isolated},

		admin: cfg.GatewayKey,
		client: http.Client{
			Transport: peer,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				// 将重定向响应交给网关处理，阻止出站 HTTP 客户端自动访问 Location 指向的新地址。
				return http.ErrUseLastResponse
			},
		},
	}

	replace := func(next config.Config) { g.pool.Store(newPool(next)) }
	replace(cfg)
	// ServeMux 按请求方法和路径选择 handler。这里注册三类入口。
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+CodexLoginPath+"/models", g.codexLoginRequest)
	mux.HandleFunc("POST "+CodexLoginPath+"/responses", g.codexLoginRequest)
	mux.HandleFunc("POST "+CodexLoginPath+"/responses/compact", g.codexLoginRequest)

	// GET /healthz 用于探测网关进程是否能接收请求，直接返回 200 和 {"status":"ok"}。
	// 无需 Key，也不检查模型上游是否可用。
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, 200, map[string]string{"status": "ok"})
	})

	// 三个 POST 模型接口共用 g.handle，统一处理鉴权、限流和选路。
	// /v1/chat/completions 接收 OpenAI 聊天请求，按 Chat Completions 格式转发 JSON 或 SSE。
	// /v1/messages 接收 Anthropic Messages 请求，转为 Chat Completions 请求发给上游，
	// 再把上游的 JSON 或 SSE 转回 Anthropic Messages 格式。
	// /v1/responses 接收 OpenAI Responses 请求，转发到上游同名接口并回传原生 JSON 或 SSE。
	for _, path := range []string{chatCompletionsPath, messagesPath, responsesPath} {
		mux.HandleFunc("POST "+path, g.handle)
	}

	// 两个观测入口都由 g.observe 验证 Authorization 里的 Bearer 管理 Key。
	// GET /metrics 返回 Prometheus 文本指标，供监控系统采集请求数、用量和耗时等数据。
	mux.HandleFunc("GET /metrics", g.observe)
	// GET /dashboard 返回 HTML 看板，供人查看本次网关启动以来的运行统计。
	mux.HandleFunc("GET /dashboard", g.observe)
	return mux, replace, g.stats.snapshot
}

// writeJSON 必须先设置响应头，再写状态码。写出状态码后无法修改头部。
func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
