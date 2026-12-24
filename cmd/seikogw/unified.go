package main

// unified.go 维护对外模型目录，并把未隐藏的 API 与订阅模型合成统一网关路由。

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

// index 是模型目录的本地索引，保存在数据库旁的 JSON 文件中。
type index struct {
	Reference   models.Reference
	ReferenceAt int64
	Details     map[string]map[string]models.Metadata
	Prices      map[string]models.Price
	Groups      []routegroup.Group
	Names       map[string][]string
	Hidden      map[string]bool
}

func readIndex() (index, string, error) {
	path, e := databasePath()
	var i index
	path += ".models.json"
	if e == nil {
		e = localfile.Read(path, &i)
	}
	if i.Details == nil {
		i.Details = map[string]map[string]models.Metadata{}
	}
	if i.Prices == nil {
		i.Prices = map[string]models.Price{}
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

// SyncSource 向远端拉取模型名并写入本地索引。网络请求在锁外进行，失败时保留上次目录。
func (d *Desktop) SyncSource(provider, key int64, id string) error {
	var names []string
	details := map[string]models.Metadata{}
	if id != "" {
		ms, e := d.PlanModels(id)
		if e != nil {
			return e
		}
		for _, m := range ms {
			names = append(names, m.Slug)
			details[m.Slug] = m.Meta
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
		names, e = discoverInto(ctx, p, details)
		if e != nil {
			return e
		}
	}
	s := models.Source{Provider: provider, Key: key, Plan: id}
	d.mu.Lock()
	defer d.mu.Unlock()
	i, path, e := readIndex()
	if e != nil {
		return errors.New("无法读取本地模型目录")
	}
	i.Names[s.Prefix()] = names
	i.Details[s.Prefix()] = details
	if e = localfile.Write(path, i); e != nil {
		return errors.New("无法保存本地模型目录")
	}
	if e = d.reloadUnified(); e != nil {
		return errors.New("目录已保存，网关更新失败")
	}
	return nil
}
func (d *Desktop) directory() (index, []models.Model, []config.SavedProvider, error) {
	i, _, e := readIndex()
	if e != nil {
		return i, nil, nil, e
	}
	ss, rows, e := d.sources()
	urls := map[int64]string{}
	for _, p := range rows {
		urls[p.ID] = p.URL
	}
	ms := []models.Model{}
	for _, s := range ss {
		for _, m := range models.Build(s, i.Names[s.Prefix()]) {
			m.Meta = i.Details[s.Prefix()][m.Upstream]
			if s.Plan == "" {
				m.Meta = i.Reference.Supplement(urls[s.Provider], m.Upstream, m.Meta, i.ReferenceAt)
			}
			if m.Meta.Window > 0 {
				m.Context = m.Meta.Window
			}
			if v, ok := i.Prices[m.ID]; ok {
				m.Meta.Price = &v
				m.Meta.Local = true
				m.Meta.ReferencePrice = false
			}
			if s.Plan != "" {
				m.Meta.Price = nil
			}
			ms = append(ms, m)
		}
	}
	for _, g := range i.Groups {
		if m, err := g.Model(ms, i.Hidden); err == nil {
			ms = append(ms, m)
		}
	}
	return i, append(ms, d.remoteModels()...), rows, e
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
		if s.Provider == 0 && s.Plan == "" {
			if link := d.remoteLink(m.ID); link != nil {
				t.Relay = modelRelay{link, m.Upstream}
				t.Source = config.SourceRef{Kind: "peer", Account: link.Grant.ID}
				t.ResponsesOnly = true
				plans = append(plans, t)
			}
			continue
		}
		if s.Plan == "" {
			if v := m.Meta.Price; v != nil && v.Valid() {
				t.InputPerMillion = v.Input
				t.OutputPerMillion = v.Output
				t.CachePerMillion = v.Cache
			}
			api = append(api, t)
			continue
		}
		// 订阅模型不能走数据库凭证展开，单独标成 Responses 线路，并要求流式完成事件。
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

// StartUnified 按当前模型目录启动统一网关。目录为空时拒绝启动。
func (d *Desktop) StartUnified(port int) error { return d.startUnified(port, false) }

// 登录模式的上游来自 Codex 当前请求，不必先添加 API 供应商。
func (d *Desktop) StartCodexGateway(port int) error { return d.startUnified(port, true) }

func (d *Desktop) startUnified(port int, login bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.srv != nil && d.route == unifiedRoute {
		if d.address != fmt.Sprintf("127.0.0.1:%d", port) {
			return fmt.Errorf("统一网关已在 %s 运行，切换端口请先停止网关", d.address)
		}
		return nil
	}
	cfg, e := d.unified()
	if e != nil {
		return e
	}
	if len(cfg.Policy.Targets) == 0 && !login {
		return errors.New("请先在供应商同步模型并检查模型可见性")
	}
	p, _, e := loadService()
	if e != nil {
		return e
	}
	if e = checkServicePort(p, port); e != nil {
		return e
	}
	if e = d.serveGateway(cfg, unifiedRoute, "", port, false, 0, login); e != nil {
		return e
	}
	d.applyGrants(p, cfg)
	return nil
}

type PublishedModel struct {
	models.Model
	Hidden bool // 用户是否在模型库中隐藏了该模型
}

// Directory 返回对外模型清单，并标出用户隐藏的条目。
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

// SetVisible 隐藏或重新显示一个模型。仍被客户端使用的模型不能隐藏。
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
		// A hidden member makes the whole group unavailable.
		affected := map[string]bool{id: true}
		for _, group := range i.Groups {
			if slices.Contains(group.IDs, id) {
				affected[group.ID()] = true
			}
		}
		for name, g := range p.Clients {
			if n := slices.IndexFunc(g.IDs, func(key string) bool { return affected[key] }); n >= 0 {
				return fmt.Errorf("请先在 %s 的模型列表移除 %s", name, g.IDs[n])
			}
		}
		for _, r := range d.runs {
			if affected[r.launch.Model] {
				return errors.New("请先结束使用此模型的任务入口")
			}
		}
		for _, l := range d.launch {
			if affected[l.Model] {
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

func (d *Desktop) SetModelPrice(id string, price models.Price, clear bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	i, path, e := readIndex()
	if e != nil {
		return e
	}
	_, ms, _, e := d.directory()
	if e != nil {
		return e
	}
	if !slices.ContainsFunc(ms, func(m models.Model) bool { return m.ID == id && m.Source.Provider > 0 }) {
		return errors.New("请刷新 API 目录")
	}
	if clear {
		delete(i.Prices, id)
	} else if price.Valid() {
		i.Prices[id] = price
	} else {
		return errors.New("输入和输出单价须为正，缓存单价不能为负")
	}
	if e = localfile.Write(path, i); e != nil {
		return e
	}
	return d.reloadUnified()
}
