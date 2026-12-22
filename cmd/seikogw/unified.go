package main

import (
	"context"
	"errors"
	"fmt"
	models "github.com/yyy144250/seikogw/internal/catalog"
	"github.com/yyy144250/seikogw/internal/config"
	"github.com/yyy144250/seikogw/internal/localfile"
	"github.com/yyy144250/seikogw/internal/plan"
	"github.com/yyy144250/seikogw/internal/routegroup"
	"slices"
	"time"
)

const unifiedRoute int64 = -3

type index struct {
	Groups []routegroup.Group
	Names  map[string][]string
	Hidden map[string]bool
}

func readIndex() (index, string, error) {
	path, e := databasePath()
	var i index
	path += ".models.json"
	if e == nil {
		e = localfile.Read(path, &i)
	}
	if i.Names == nil {
		i.Names = map[string][]string{}
	}
	if i.Hidden == nil {
		i.Hidden = map[string]bool{}
	}
	return i, path, e
}
func (d *Desktop) sources() ([]models.Source, []config.SavedProvider, error) {
	rows, e := catalog()
	if e != nil {
		return nil, nil, e
	}
	var ss []models.Source
	for _, p := range rows {
		if p.Enabled {
			for _, k := range p.Keys {
				if k.Enabled && k.Source != "pending" {
					ss = append(ss, models.Source{Provider: p.ID, Key: k.ID, Label: fmt.Sprintf("%s · %s #%d", p.Name, k.Name, k.ID)})
				}
			}
		}
	}
	if d.plans != nil {
		a, e := d.PlanAccounts()
		if e != nil {
			return nil, nil, e
		}
		for _, v := range a {
			ss = append(ss, models.Source{Plan: v.ID, Label: "ChatGPT · " + config.PlanSource(v.ID).Account[:8]})
		}
	}
	return ss, rows, nil
}

// Remote discovery runs outside the listener lock. Failed refreshes keep the last catalog.
func (d *Desktop) SyncSource(provider, key int64, id string) error {
	var names []string
	if id != "" {
		ms, e := d.PlanModels(id)
		if e != nil {
			return e
		}
		for _, m := range ms {
			names = append(names, m.Slug)
		}
	} else {
		rows, e := catalog()
		if e != nil {
			return e
		}
		p, e := accountProvider(rows, provider, key)
		if e != nil {
			return e
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		names, e = discover(ctx, p)
		if e != nil {
			return e
		}
	}
	s := models.Source{Provider: provider, Key: key, Plan: id}
	d.mu.Lock()
	defer d.mu.Unlock()
	i, path, e := readIndex()
	if e != nil {
		return e
	}
	i.Names[s.Prefix()] = names
	if e = localfile.Write(path, i); e != nil {
		return e
	}
	return d.reloadUnified()
}
func (d *Desktop) directory() (index, []models.Model, []config.SavedProvider, error) {
	i, _, e := readIndex()
	if e != nil {
		return i, nil, nil, e
	}
	ss, rows, e := d.sources()
	ms := []models.Model{}
	for _, s := range ss {
		ms = append(ms, models.Build(s, i.Names[s.Prefix()])...)
	}
	for _, g := range i.Groups {
		if m, err := g.Model(ms, i.Hidden); err == nil {
			ms = append(ms, m)
		}
	}
	return i, ms, rows, e
}
func (d *Desktop) unified() (config.Config, error) {
	i, ms, rows, e := d.directory()
	if e != nil {
		return config.Config{}, e
	}
	var api, plans []config.Target
	for _, m := range ms {
		if i.Hidden[m.ID] || m.Source.Label == "路由组" {
			continue
		}
		s := m.Source
		t := config.Target{ProviderID: s.Provider, AccountID: s.Key, Model: m.ID, UpstreamModel: m.Upstream}
		if s.Plan == "" {
			api = append(api, t)
			continue
		}
		t.Source = config.PlanSource(s.Plan)
		t.ProviderID = planRoute
		t.ResponsesOnly = true
		t.RequireCompleted = true
		driver := plan.Driver{Store: d.plans, ID: s.Plan}
		driver.LoadQuota()
		t.Driver = driver
		plans = append(plans, t)
	}
	cfg, e := config.MappedRoutes(rows, api)
	if e != nil {
		return config.Config{}, e
	}
	cfg.Policy.Targets = append(cfg.Policy.Targets, plans...)
	base := cfg.Policy.Targets
	for _, g := range i.Groups {
		if _, err := g.Model(ms, i.Hidden); err == nil && !i.Hidden[g.ID()] {
			cfg.Policy.Targets = append(cfg.Policy.Targets, g.Targets(base)...)
		}
	}
	return cfg, nil
}
func (d *Desktop) reloadUnified() error {
	if d.srv == nil || d.route != unifiedRoute {
		return nil
	}
	cfg, e := d.unified()
	p, _, err := loadService()
	if err != nil {
		p = serviceProfile{}
	}
	d.applyGrants(p, cfg)
	e = errors.Join(e, err)
	d.replace(cfg)
	d.active = len(cfg.Policy.Targets)
	return e
}
func (d *Desktop) StartUnified(port int) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.srv != nil && d.route == unifiedRoute {
		return nil
	}
	cfg, e := d.unified()
	if e != nil {
		return e
	}
	if len(cfg.Policy.Targets) == 0 {
		return errors.New("请先在供应商同步模型并检查模型可见性")
	}
	p, _, e := loadService()
	if e != nil {
		return e
	}
	if e = checkServicePort(p, port); e != nil {
		return e
	}
	if e = d.serve(cfg, unifiedRoute, "", port, false, 0); e != nil {
		return e
	}
	d.applyGrants(p, cfg)
	return nil
}

type PublishedModel struct {
	models.Model
	Hidden bool
}

func (d *Desktop) Directory() ([]PublishedModel, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	i, ms, _, e := d.directory()
	out := make([]PublishedModel, 0, len(ms))
	for _, m := range ms {
		out = append(out, PublishedModel{m, i.Hidden[m.ID]})
	}
	return out, e
}
func (d *Desktop) SetVisible(id string, on bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	i, path, e := readIndex()
	if e != nil {
		return e
	}
	if !on {
		p, _, e := loadService()
		if e != nil {
			return e
		}
		for name, g := range p.Clients {
			if slices.Contains(g.IDs, id) {
				return fmt.Errorf("请先在 %s 的模型列表移除此模型", name)
			}
		}
		for _, l := range d.launch {
			if l.Model == id {
				return errors.New("请先断开正在使用此模型的启动器")
			}
		}
		i.Hidden[id] = true
	} else {
		delete(i.Hidden, id)
	}
	if e = localfile.Write(path, i); e != nil {
		return e
	}
	return d.reloadUnified()
}
