package server

import (
	"context"
	"net/http"
	"sync/atomic"
)

// 每次桌面接入独立发放令牌。普通网关请求仍按客户端提交的模型选路。
type CodexBinding struct{ active atomic.Pointer[codexSession] }
type codexSession struct {
	token, model string
	allowed      map[string]bool
	last         atomic.Pointer[CodexResult]
}
type CodexResult struct {
	Requested, Upstream string
	Provider            int64
	Status              int
	At                  int64
}

func (b *CodexBinding) Last() *CodexResult {
	if a := b.active.Load(); a != nil {
		return a.last.Load()
	}
	return nil
}

type codexModelKey struct{}

func (b *CodexBinding) Bind(token, model string) {
	if token == "" {
		b.active.Store(nil)
		return
	}
	b.active.Store(&codexSession{token: token, model: model})
}
func (b *CodexBinding) BindList(token, model string, ids []string) {
	if len(ids) == 0 {
		b.Bind(token, model)
		return
	}
	allowed := map[string]bool{}
	for _, id := range ids {
		allowed[id] = true
	}
	b.active.Store(&codexSession{token: token, allowed: allowed})
}
func (b *CodexBinding) Token() string {
	if a := b.active.Load(); a != nil {
		return a.token
	}
	return ""
}
func (b *CodexBinding) Handler(next http.Handler, gatewayKey string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if a := b.active.Load(); a != nil && r.Method == "POST" && r.URL.Path == responsesPath && r.Header.Get("Authorization") == "Bearer "+a.token {
			r = r.Clone(context.WithValue(r.Context(), codexModelKey{}, a))
			r.Header.Set("Authorization", "Bearer "+gatewayKey)
		}
		next.ServeHTTP(w, r)
	})
}
