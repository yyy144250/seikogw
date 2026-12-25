package server

// codex_binding.go 为桌面接入的 Codex 发放独立令牌，并记录最近一次上游结果。

import (
	"context"
	"net/http"
	"strings"
	"sync/atomic"
)

// 每次桌面接入独立发放令牌。普通网关请求仍按客户端提交的模型选路。
// active 指向当前接入会话。未接入时为空。
type CodexBinding struct{ active atomic.Pointer[codexSession] }

const CodexCatalogPath = "/v1/seikogw/codex/models"

type codexSession struct {
	login        bool
	builtinID    string
	catalog      []byte
	token, model string
	allowed      map[string]bool
	last         atomic.Pointer[CodexResult]
}
type CodexResult struct {
	Native    bool
	Builtin   bool
	Outcome   string
	Requested string // 客户端原本请求的模型
	Upstream  string // 实际发给上游的模型
	Provider  int64  // 实际供应商 ID
	Status    int    // 最终 HTTP 状态
	At        int64  // 完成时间，Unix 毫秒
}

// Last 返回当前接入会话最近一次请求结果。
func (b *CodexBinding) Last() *CodexResult {
	if a := b.active.Load(); a != nil {
		return a.last.Load()
	}
	return nil
}

type codexModelKey struct{}

// Bind 启用或清除桌面 Codex 接入令牌和模型。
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
	b.BindCatalog(token, ids, nil)
}

// BindCatalog 同时发布目录和请求白名单，避免换绑时选到另一轮的模型。
func (b *CodexBinding) BindCatalog(token string, ids []string, catalog []byte) {
	if token == "" || len(ids) == 0 {
		b.active.Store(nil)
		return
	}
	allowed := map[string]bool{}
	for _, id := range ids {
		allowed[id] = true
	}
	b.active.Store(&codexSession{token: token, allowed: allowed, catalog: append([]byte(nil), catalog...)})
}
func (b *CodexBinding) Token() string {
	if a := b.active.Load(); a != nil {
		return a.token
	}
	return ""
}

// Handler 在令牌匹配时改写请求模型，其余请求交给共享网关。
func (b *CodexBinding) Handler(next http.Handler, gatewayKey string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a := b.active.Load()
		if strings.HasPrefix(r.URL.Path, CodexBuiltinPath) {
			if a == nil || a.builtinID == "" || !b.serveBuiltin(w, r, a, next) {
				http.Error(w, "SeikoGW: inactive Codex endpoint. Check the Codex desktop connection in SeikoGW, then reopen Codex.", http.StatusNotFound)
			}
			return
		}
		if a != nil && a.login && r.Header.Get(CodexLoginHeader) == a.token && (r.URL.Path == CodexLoginPath+"/models" || r.URL.Path == CodexLoginPath+"/responses" || r.URL.Path == CodexLoginPath+"/responses/compact") {
			r = r.Clone(context.WithValue(r.Context(), codexModelKey{}, a))
			r.Header.Del(CodexLoginHeader)
			next.ServeHTTP(w, r)
			return
		}
		if r.URL.Path == CodexCatalogPath {
			w.Header().Set("Cache-Control", "no-store")
			if a == nil || a.login || len(a.catalog) == 0 || r.Method != http.MethodGet {
				http.NotFound(w, r)
				return
			}
			if r.Header.Get("Authorization") != "Bearer "+a.token {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.Write(a.catalog)
			return
		}
		if a != nil && !a.login && r.Method == "POST" && r.URL.Path == responsesPath && r.Header.Get("Authorization") == "Bearer "+a.token {
			r = r.Clone(context.WithValue(r.Context(), codexModelKey{}, a))
			r.Header.Set("Authorization", "Bearer "+gatewayKey)
		}
		next.ServeHTTP(w, r)
	})
}
