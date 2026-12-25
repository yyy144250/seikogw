package main

// profiles.go 保存统一网关的端口和客户端授权，供桌面重启后恢复接入。

import (
	"errors"
	"github.com/google/uuid"
	"github.com/yyy144250/seikogw/internal/config"
	"github.com/yyy144250/seikogw/internal/localfile"
	"github.com/yyy144250/seikogw/internal/server"
	"slices"
)

type clientGrant struct {
	Original []byte   // 接入前的配置原文
	Applied  [32]byte // 接入后配置的摘要，用于发现用户后来的修改
	Exact    bool     // 是否要求配置与接入结果完全一致
	Path     string   // 被托管的配置文件路径
	Token    string   // 该客户端专用的网关访问密钥
	IDs      []string // 允许该客户端使用的模型 ID
}
type serviceProfile struct {
	Port    int                    // 统一网关端口
	Clients map[string]clientGrant // 按客户端名保存的接入授权
}

func loadService() (serviceProfile, string, error) {
	path, e := databasePath()
	path += ".service.json"
	var p serviceProfile
	if e == nil {
		e = localfile.Read(path, &p)
	}
	if p.Clients == nil {
		p.Clients = map[string]clientGrant{}
	}
	return p, path, e
}
func (p *serviceProfile) grant(name string, ids []string) clientGrant {
	g := p.Clients[name]
	if g.Token == "" {
		g.Token = uuid.NewString()
	}
	g.IDs = slices.Clone(ids)
	p.Clients[name] = g
	return g
}
func (g clientGrant) scoped(cfg config.Config) config.Config {
	cfg.GatewayKey = g.Token
	targets := cfg.Policy.Targets
	cfg.Policy.Targets = nil
	for _, t := range targets {
		if t.Model != "" && slices.Contains(g.IDs, t.Model) {
			cfg.Policy.Targets = append(cfg.Policy.Targets, t)
		}
	}
	return cfg
}

// applyGrants 按客户端授权重建分流表。调用方必须持有 Desktop.mu。
// 已有处理器只热更新配置，避免刷新目录时把该客户端的计数清零。
func (d *Desktop) applyGrants(p serviceProfile, cfg config.Config) {
	d.refreshRuns(cfg)
	keep := map[string]func(config.Config){}
	for name, g := range p.Clients {
		if g.Token == "" {
			continue
		}
		c := g.scoped(cfg)
		// 已有处理器只热更新上游，避免刷新目录时把该客户端的额度和计数清零。
		if replace := d.grants[g.Token]; replace != nil {
			replace(c)
			keep[g.Token] = replace
			continue
		}
		h, replace, _ := server.NewTrackedFor(c, d.tracker, name)
		d.clients.entries.Store(g.Token, h)
		keep[g.Token] = replace
	}
	for k := range d.grants {
		if keep[k] == nil {
			d.clients.entries.Delete(k)
		}
	}
	d.grants = keep
}
func (d *Desktop) resumeService() error {
	p, _, e := loadService()
	if e != nil {
		return e
	}
	if len(p.Clients) > 0 {
		return d.StartUnified(p.Port)
	}
	if login := savedCodexLogin(); login != nil {
		return d.StartUnified(login.port)
	}
	return nil
}
func checkServicePort(p serviceProfile, port int) error {
	if len(p.Clients) > 0 && port != p.Port {
		return errors.New("请使用已接入客户端绑定的端口，或先断开客户端")
	}
	return nil
}
func coveredModels(cfg config.Config) int {
	seen := map[string]bool{}
	for _, t := range cfg.Policy.Targets {
		seen[t.Model] = true
	}
	return len(seen)
}
