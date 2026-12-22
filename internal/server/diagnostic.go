package server

// diagnostic.go 把传输失败归成固定标签，历史记录不保存上游原文或任意错误码。

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"time"
)

// Only fixed labels may enter history. Never persist upstream messages or arbitrary codes.
func transportFailure(err error) string {
	var dns *net.DNSError
	var cert x509.UnknownAuthorityError
	var netErr net.Error
	switch {
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &netErr) && netErr.Timeout():
		return "上游连接或响应超时"
	case errors.As(err, &dns):
		return "上游域名解析失败"
	case errors.As(err, &cert):
		return "上游 TLS 证书不受信任"
	default:
		return "上游连接失败或在响应头之前中断"
	}
}

func (r *record) terminal(data []byte) {
	if r.completed || r.failureStatus != 0 {
		return
	}
	type cause struct{ Code, Type string }
	var v struct {
		Type, Code string
		Error      cause
		Response   struct{ Error cause }
	}
	if json.Unmarshal(data, &v) != nil {
		return
	}
	switch v.Type {
	case "response.completed":
		r.completed = true
		return
	case "response.incomplete":
		r.failureStatus, r.failure = 422, "上游未完成生成（response.incomplete）"
		return
	case "error", "response.failed":
	default:
		return
	}
	r.failureStatus, r.failure = 502, "上游流返回失败事件"
	for _, code := range []string{v.Response.Error.Code, v.Error.Code, v.Code, v.Response.Error.Type, v.Error.Type} {
		switch code {
		case "subscription_sharing_usage_limit_exceeded", "rate_limit_exceeded", "insufficient_quota":
			r.failureStatus, r.failure = 429, "订阅额度或请求速率受限"
		case "subscription_sharing_usage_unavailable":
			r.failureStatus, r.failure = 503, "订阅用量服务暂不可用"
		case "invalid_request_error", "invalid_request", "unsupported_parameter", "unsupported_value":
			r.failureStatus, r.failure = 400, "上游不接受请求参数或工具"
		case "context_length_exceeded":
			r.failureStatus, r.failure = 400, "请求超出模型上下文长度"
		case "invalid_token", "authentication_error", "invalid_api_key":
			r.failureStatus, r.failure = 401, "上游授权失效，请重新授权"
		case "permission_denied", "permission_error":
			r.failureStatus, r.failure = 403, "当前授权无权访问"
		case "model_not_found":
			r.failureStatus, r.failure = 404, "模型不可用，请刷新目录"
		default:
			continue
		}
		return
	}
}

// A dedicated route cannot fail over. Explain its cooldown even on a fresh request.
func (p *pool) pause(model, scene string) (int, string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.targets) != 1 {
		return 0, ""
	}
	t := p.targets[0]
	if t.Model != "" && t.Model != model || t.Scene != "" && t.Scene != scene {
		return 0, ""
	}
	if seconds := int(math.Ceil(time.Until(t.until).Seconds())); seconds > 0 {
		return seconds, fmt.Sprintf("上游冷却中，%d 秒后重试（前次状态 %d）", seconds, t.lastStatus)
	}
	if t.probing {
		return 1, "正在检查上游是否恢复"
	}
	return 0, ""
}
