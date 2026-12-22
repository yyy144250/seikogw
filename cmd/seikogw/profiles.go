package main

import (
	"errors"
	"github.com/google/uuid"
	"github.com/yyy144250/seikogw/internal/config"
	"github.com/yyy144250/seikogw/internal/localfile"
	"github.com/yyy144250/seikogw/internal/server"
	"slices"
)

type clientGrant struct {
	Original []byte
	Applied  [32]byte
	Exact    bool
	Path     string
	Token    string
	IDs      []string
}
type serviceProfile struct {
	Port    int
	Clients map[string]clientGrant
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

// Called under Desktop.mu. Keep existing handlers so refresh doesn't reset their counters.
func (d *Desktop) applyGrants(p serviceProfile, cfg config.Config) {
	keep := map[string]func(config.Config){}
	for name, g := range p.Clients {
		if g.Token == "" {
			continue
		}
		c := g.scoped(cfg)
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
	if e != nil || len(p.Clients) == 0 {
		return e
	}
	return d.StartUnified(p.Port)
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
