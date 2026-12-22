package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/yyy144250/seikogw/internal/codebuddy"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/yyy144250/seikogw/internal/config"
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/plan"
	"github.com/yyy144250/seikogw/internal/server"
	"github.com/yyy144250/seikogw/internal/store"
)

// Desktop 的公开方法可由 WebView 调用。只返回展示字段，不把密钥和引用序列化到页面。
type Desktop struct {
	grants                map[string]func(config.Config)
	strategy              string
	clients               clientRoutes
	planChange            sync.Mutex
	plans                 *plan.Store
	browser               func(string) error
	planID                string
	codexBinding          server.CodexBinding
	chooseWork            func() (string, error)
	chatOnly              bool
	chooseRollout         func() ([]string, error)
	chooseRepo            func() (string, error)
	tracker               *insight.Tracker
	journal               *store.Journal
	dir                   string
	launch                map[string]launcher
	mu                    sync.Mutex
	srv                   *http.Server
	replace               func(config.Config)
	stats                 func() server.Summary
	route, account        int64
	active                int
	model, token, address string
}
type KeyView struct {
	ID           int64
	Name, Source string
	Enabled      bool
}
type ProviderView struct {
	ID        int64
	Name, URL string
	Enabled   bool
	Keys      []KeyView
}
type View struct {
	Strategy       string
	Protocols      []string
	Launchers      []LauncherSpec
	PlanID         string
	ChatOnly       bool
	Task           insight.Task
	Clients        map[string]launcher
	Routes         []store.Route
	Providers      []ProviderView
	Route, Account int64
	Model, Address string
	Active         int
	Running        bool
	Usage          server.Summary
}

func catalog() ([]config.SavedProvider, error) {
	db, err := openStore()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	return db.Catalog(context.Background())
}

// 清单不返回密钥。只有显式启动或刷新时才解析启用的凭证。
func (d *Desktop) State() (View, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	rows, err := catalog()
	if err != nil {
		return View{}, err
	}
	v := View{Strategy: d.strategy, Protocols: d.protocols(), Launchers: launcherSpecs, PlanID: d.planID, Account: d.account, ChatOnly: d.chatOnly, Providers: []ProviderView{}, Route: d.route, Model: d.model, Address: d.address, Running: d.srv != nil}
	if d.stats != nil {
		v.Usage = d.stats()
	}
	for _, r := range rows {
		p := ProviderView{r.ID, r.Name, r.URL, r.Enabled, []KeyView{}}
		for _, k := range r.Keys {
			p.Keys = append(p.Keys, KeyView{k.ID, k.Name, k.Source, k.Enabled})
		}
		v.Providers = append(v.Providers, p)
	}
	db, e := openStore()
	if e != nil {
		return View{}, e
	}
	defer db.Close()
	v.Routes, e = db.Routes()
	if e != nil {
		return View{}, e
	}
	v.Clients = map[string]launcher{}
	for k, l := range d.launch {
		v.Clients[k] = l
	}
	if d.tracker != nil {
		v.Task = d.tracker.Current()
	}
	v.Active = d.active
	return v, nil
}

func (d *Desktop) Add(name, url string) error {
	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()
	return db.AddProvider(context.Background(), config.Provider{Name: strings.TrimSpace(name), URL: strings.TrimSpace(url)})
}

func (d *Desktop) Rename(id int64, name string) error {
	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()
	return db.RenameProvider(context.Background(), id, strings.TrimSpace(name))
}

func (d *Desktop) AddKey(id int64, name, value string, env bool) error {
	if strings.ContainsAny(value, "\r\n\x00") || strings.TrimSpace(value) != value {
		return errors.New("请检查密钥中的空格或换行")
	}
	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()
	ctx := context.Background()
	if env {
		err = db.AddEnvKey(ctx, id, name, value)
	} else {
		err = db.SaveLocalKey(id, 0, name, value)
	}
	if err != nil {
		return err
	}
	return d.refresh(id)
}

// key 为零时新增，否则重新填写旧凭证。
func (d *Desktop) SaveLocalKey(id, key int64, name, value string) error {
	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()
	if err = db.SaveLocalKey(id, key, name, value); err != nil {
		return err
	}
	return d.refresh(id)
}
func (d *Desktop) Toggle(id, key int64, on bool) error {
	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()
	if key == 0 {
		err = db.SetProviderEnabled(context.Background(), id, on)
	} else {
		err = db.SetKeyEnabled(context.Background(), id, key, on)
	}
	if err != nil {
		return err
	}
	return d.refresh(id)
}

func (d *Desktop) Models(id int64) ([]string, error) {
	rows, err := d.discoveryCatalog(id)
	if err != nil {
		return nil, err
	}
	for _, p := range rows {
		if p.ID == id {
			return discover(context.Background(), p)
		}
	}
	return nil, store.ErrProviderNotFound
}

// 修改正在使用的供应商时自动换池。若凭证解析失败，则暂停转发，避免继续使用已禁用的 Key。
func (d *Desktop) refresh(id int64) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	clientErr := d.refreshClients(id)
	if d.route == unifiedRoute && d.srv != nil {
		return errors.Join(clientErr, d.reloadUnified())
	}
	if d.srv == nil || d.planID != "" || (d.route != -1 && id != 0 && d.route != id) {
		return clientErr
	}
	cfg, err := accountConfig(d.route, d.model, d.account)
	if err != nil {
		d.replace(config.Config{})
		d.active = 0
		return fmt.Errorf("重新加载失败，转发已暂停：%w", err)
	}
	if d.chatOnly {
		forceChat(cfg)
	}
	cfg.Strategy = d.strategy
	d.replace(cfg)
	d.active = len(cfg.Policy.Targets)
	return clientErr
}
func (d *Desktop) Reload() error { return d.refresh(0) }
func routeConfig(id int64, model string) (config.Config, error) {
	return accountConfig(id, model, 0)
}
func accountConfig(id int64, model string, key int64) (config.Config, error) {
	rows, err := catalog()
	if err == nil && key > 0 {
		var p config.SavedProvider
		p, err = accountProvider(rows, id, key)
		rows = []config.SavedProvider{p}
	}
	if err != nil {
		return config.Config{}, err
	}
	if id == -1 {
		db, e := openStore()
		if e != nil {
			return config.Config{}, e
		}
		defer db.Close()
		ts, e := db.Targets()
		if e != nil {
			return config.Config{}, e
		}
		return config.MappedRoutes(rows, ts)
	}
	return config.DesktopRoute(rows, id, model)
}

// 桌面版固定监听本机，显式启动并使用本次运行独立的访问密钥。
func (d *Desktop) Start(id int64, model string, port int) error {
	return d.start(id, model, port, false, 0)
}
func (d *Desktop) StartChat(id int64, model string, port int) error {
	if id <= 0 {
		return errors.New("请选择单个供应商")
	}
	return d.start(id, model, port, true, 0)
}
func forceChat(cfg config.Config) {
	for i := range cfg.Policy.Targets {
		cfg.Policy.Targets[i].ChatOnly = true
	}
}
func (d *Desktop) start(id int64, model string, port int, chatOnly bool, key int64) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	cfg, err := accountConfig(id, model, key)
	if err != nil {
		return err
	}
	return d.serve(cfg, id, model, port, chatOnly, key)
}

// Caller holds d.mu. All sources share one listener and one accounting path.
func (d *Desktop) serve(cfg config.Config, id int64, model string, port int, chatOnly bool, key int64) error {
	if d.srv != nil {
		return errors.New("请先停止桌面网关")
	}
	if port < 1024 || port > 65535 {
		return errors.New("端口范围 1024–65535")
	}
	if len(cfg.Policy.Targets) == 0 {
		return errors.New("供应商或全部 Key 已停用")
	}
	l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return err
	}
	cfg.GatewayKey = uuid.NewString()
	db, e := openStore()
	if e != nil {
		l.Close()
		return e
	}
	d.account = key
	d.strategy = cfg.Strategy
	d.chatOnly = chatOnly
	if chatOnly {
		forceChat(cfg)
	}
	d.journal = db.Journal()
	d.tracker = &insight.Tracker{Sink: d.journal}
	h, replace, stats := server.NewTracked(cfg, d.tracker)
	srv := &http.Server{Handler: d.clients.handler(d.codexBinding.Handler(h, cfg.GatewayKey)), ReadHeaderTimeout: 10 * time.Second}
	d.srv, d.replace, d.stats = srv, replace, stats
	d.route, d.model, d.address, d.token, d.active = id, model, l.Addr().String(), cfg.GatewayKey, len(cfg.Policy.Targets)
	go func() {
		_ = srv.Serve(l)
		d.mu.Lock()
		defer d.mu.Unlock()
		if d.srv == srv {
			d.clear()
		}
	}()
	return nil
}
func (d *Desktop) AccessKey() string { d.mu.Lock(); defer d.mu.Unlock(); return d.token }
func (d *Desktop) clear() {
	if d.journal != nil {
		d.journal.Close()
		d.journal = nil
	}
	d.tracker = nil
	d.applyGrants(serviceProfile{}, config.Config{})
	d.clearClients()
	d.strategy = ""
	d.planID = ""
	d.account = 0
	d.srv = nil
	d.token = ""
	d.codexBinding.Bind("", "")
	d.active = 0
	d.replace = nil
}
func (d *Desktop) Stop() {
	d.mu.Lock()
	defer d.mu.Unlock()
	// 先停止接单，给正在执行的请求留出记录用量的时间，再排空写入队列。
	if d.srv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if d.srv.Shutdown(ctx) != nil {
			d.srv.Close()
		}
	}
	d.clear()
}

func (d *Desktop) Edit(id int64, name, url string) error {
	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()
	if err = db.Edit(id, name, url); err != nil {
		return err
	}
	return d.refresh(id)
}
func (d *Desktop) Remove(id, key int64) error {
	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()
	return errors.Join(db.Remove(id, key), d.refresh(id))
}

func (d *Desktop) SaveRoute(r store.Route) error {
	db, e := openStore()
	if e != nil {
		return e
	}
	defer db.Close()
	if e = db.SaveRoute(r); e != nil {
		return e
	}
	return d.refresh(-1)
}
func (d *Desktop) DeleteRoute(id int64) error {
	db, e := openStore()
	if e != nil {
		return e
	}
	defer db.Close()
	if e = db.DeleteRoute(id); e != nil {
		return e
	}
	return d.refresh(-1)
}

func (d *Desktop) CodeBuddyQuota(token string) (codebuddy.Quota, error) {
	return codebuddy.Balance(context.Background(), strings.TrimSpace(token))
}

func (d *Desktop) StartRoutes(port int, strategy string) error {
	if strategy != "" && strategy != "cost" && strategy != "speed" {
		return errors.New("未知路由策略")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	cfg, e := routeConfig(-1, "")
	if e != nil {
		return e
	}
	cfg.Strategy = strategy
	return d.serve(cfg, -1, "", port, false, 0)
}
