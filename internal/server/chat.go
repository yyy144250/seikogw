package server

import (
	"github.com/yyy144250/seikogw/internal/config"

	"net/http"
	"net/http/httputil"
	"net/url"
)

const chatCompletionsPath = "/v1/chat/completions"

// newChatProxy 创建 Chat Completions 透传处理器，校验网关 Key 并设置上游凭证。
// 响应由反向代理直接回传，SSE 刷新和请求取消也由反向代理处理。
func newChatProxy(cfg config.Config) http.Handler {
	upstream, err := url.Parse(cfg.UpstreamURL)
	if err != nil || upstream.Host == "" ||
		(upstream.Scheme != "http" && upstream.Scheme != "https") {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, http.StatusNotImplemented, map[string]string{
				"error": "configure SEIKOGW_UPSTREAM_URL",
			})
		})
	}

	proxy := &httputil.ReverseProxy{
		Rewrite: func(req *httputil.ProxyRequest) {
			// 把出站请求发到配置好的上游地址。
			req.SetURL(upstream)

			// Authorization 可能是客户端发给网关的凭证。
			// 先从出站请求中删除它，避免把网关 Key 传给上游。
			req.Out.Header.Del("Authorization")

			// 上游只收到网关配置的上游 Key。
			// 本地 mock 可以把这个 Key 留空。
			if cfg.UpstreamKey != "" {
				req.Out.Header.Set("Authorization", "Bearer "+cfg.UpstreamKey)
			}
		},
	}

	return http.HandlerFunc((func(w http.ResponseWriter, r *http.Request) {
		// 入站：配置了网关 Key 时，先验证客户端发来的凭证。
		if !validGatewayKey(r, cfg.GatewayKey) {
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "invalid gateway API key",
			})
			return
		}

		proxy.ServeHTTP(w, r)
	}))

}
