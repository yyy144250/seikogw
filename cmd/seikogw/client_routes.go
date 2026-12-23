package main

// client_routes.go 按客户端令牌把请求分到独立上游，避免多个启动器共用同一把密钥。

import (
	"errors"
	"net/http"
	"strings"
	"sync"

	"github.com/google/uuid"
	"github.com/yyy144250/seikogw/internal/config"
	"github.com/yyy144250/seikogw/internal/server"
)

// Separate lock from Desktop.mu: Shutdown waits for handlers while holding it.
// entries 把客户端令牌映射到独立处理器。未命中的请求走共享网关。
type clientRoutes struct{ entries sync.Map }

func (m *clientRoutes) handler(shared http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("X-Api-Key")
		if auth := r.Header.Get("Authorization"); auth != "" {
			key = strings.TrimPrefix(auth, "Bearer ")
		}
		if h, ok := m.entries.Load(key); ok {
			h.(http.Handler).ServeHTTP(w, r)
			return
		}
		shared.ServeHTTP(w, r)
	})
}

// ConnectAccount 为客户端创建锁定到一把密钥的独立线路。
func (d *Desktop) ConnectAccount(client, model string, provider, key int64) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.srv == nil || provider <= 0 || key <= 0 {
		return "", errors.New("请启动网关并选择账号")
	}
	cfg, e := accountConfig(provider, model, key)
	if e != nil {
		return "", e
	}
	if len(cfg.Policy.Targets) != 1 {
		return "", errors.New("账号不可用")
	}
	return d.pinClient(client, model, provider, key, cfg)
}
func (d *Desktop) pinClient(client, model string, provider, key int64, cfg config.Config) (string, error) {
	if _, exists := d.launch[client]; exists {
		return "", errors.New("请先断开原启动器")
	}
	cfg.GatewayKey = uuid.NewString()
	h, replace, _ := server.NewTrackedFor(cfg, d.tracker, client)
	cmd, e := d.installLauncher(client, model, 0, cfg.GatewayKey)
	if e != nil {
		return "", e
	}
	l := d.launch[client]
	l.Provider = provider
	l.Account = key
	l.replace = replace
	l.token = cfg.GatewayKey
	d.launch[client] = l
	d.clients.entries.Store(l.token, h)
	return cmd, nil
}
func (d *Desktop) refreshClients(id int64) error {
	var failure error
	for name, l := range d.launch {
		if l.replace == nil || id != 0 && id != l.Provider {
			continue
		}
		cfg, e := accountConfig(l.Provider, l.Model, l.Account)
		l.Paused = e != nil || len(cfg.Policy.Targets) != 1
		if l.Paused {
			cfg = config.Config{}
			failure = errors.New("独立线路账号不可用，已暂停该线路")
		}
		l.replace(cfg)
		d.launch[name] = l
	}
	return failure
}
