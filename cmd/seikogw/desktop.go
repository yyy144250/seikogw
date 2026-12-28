package main

// desktop.go 实现桌面端可被页面调用的管理方法，并启动只监听回环地址的网关。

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
	traces          traceService
	agent           agentAccess
	ext             extensionHost
	analysis        analysisSession
	live            *server.LiveMonitor
	projectLaunches []launcher
	chooseProject   func() (string, error)
	openTerminal    func(dir, script string) error

	bench         benchmarkSession
	launchKeys    map[string]string
	shared        http.Handler
	devices       deviceHub
	runs          map[string]*taskRun
	grants        map[string]func(config.Config) // 统一网关下各客户端令牌对应的热更新函数
	strategy      string                         // 当前桌面选路策略
	clients       clientRoutes                   // 按客户端令牌分发到独立处理器
	planChange    sync.Mutex                     // 串行化订阅启动和撤销，避免交叉改池
	plans         *plan.Store                    // 订阅授权存储
	browser       func(string) error             // 打开系统浏览器
	planID        string                         // 当前订阅网关使用的账号 ID
	codexBinding  server.CodexBinding            // Codex 桌面端接入令牌
	chooseWork    func() (string, error)         // 选择启动客户端的工作目录
	chatOnly      bool                           // 当前网关是否强制走 Chat
	chooseRollout func() ([]string, error)       // 选择 Codex 会话文件
	chooseRepo    func() (string, error)         // 选择要关联的 Git 仓库
	tracker       *insight.Tracker               // 当前任务计量
	journal       *store.Journal                 // 用量异步写入队列
	dir           string                         // 本次网关会话的启动器目录
	launch        map[string]launcher            // 已接入客户端的启动器
	mu            sync.Mutex                     // 保护网关运行状态
	srv           *http.Server                   // 正在运行的桌面网关
	replace       func(config.Config)            // 热替换上游池
	stats         func() server.Summary          // 读取进程内汇总
	route         int64                          // 当前模式：供应商 ID，或 -1/-2/-3
	account       int64                          // 锁定的密钥 ID。0 表示未锁定
	active        int                            // 当前上游候选数量
	model         string                         // 单模型模式下锁定的模型名
	token         string                         // 本次网关访问密钥
	address       string                         // 当前监听地址
}
type KeyView struct {
	ID      int64  // 密钥稳定 ID
	Name    string // 用户备注名
	Source  string // 来源：env、local 或 pending
	Enabled bool   // 是否参与选路
}
type ProviderView struct {
	ID      int64     // 供应商稳定 ID
	Name    string    // 显示名称
	URL     string    // 上游地址
	Enabled bool      // 供应商总开关
	Keys    []KeyView // 该供应商下的密钥清单，不含密钥原文
}
type View struct {
	LatestProject      *projectLaunchView
	CodexBackupPresent bool // 仅表示发现备份文件，不证明配置有效或已绑定

	Runs      []RunView
	Strategy  string              // 当前选路策略
	Protocols []string            // 当前网关开放的协议
	Launchers []LauncherSpec      // 可自动启动的客户端
	PlanID    string              // 当前订阅账号。非订阅模式为空
	ChatOnly  bool                // 是否强制 Chat
	Task      insight.Task        // 当前任务
	Managed   []string            // 仅提供已配置入口的标识
	Clients   map[string]launcher // 已接入客户端
	Routes    []store.Route       // 已保存的别名路由
	Providers []ProviderView      // 供应商清单
	Route     int64               // 当前网关模式
	Account   int64               // 锁定的密钥 ID
	Model     string              // 锁定的模型名
	Address   string              // 监听地址
	Active    int                 // 可用上游数量
	Running   bool                // 网关是否在运行
	Usage     server.Summary      // 本次启动以来的汇总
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
	if p, _, err := loadService(); err == nil {
		for k := range p.Clients {
			v.Managed = append(v.Managed, k)
		}
	}
	v.CodexBackupPresent = codexBackupPresent()
	if d.codexBinding.Token() != "" {
		v.Managed = append(v.Managed, "codex-app")
	}
	if n := len(d.projectLaunches); n > 0 {
		last := d.projectLaunches[n-1]
		label, err := db.LinkedProject("launcher:" + last.Revision)
		if err != nil {
			return View{}, err
		}
		last.Latest = last.latest.Load()
		v.LatestProject = &projectLaunchView{Project: label, Entry: last}
	}
	v.Clients = map[string]launcher{}
	for k, l := range d.launch {
		if l.latest != nil {
			l.Latest = l.latest.Load()
		}
		v.Clients[k] = l
	}
	if d.tracker != nil {
		v.Task = d.tracker.Current()
	}
	v.Runs = d.runViews()
	v.Active = d.active
	if d.codexBinding.UsesLogin() {
		v.Active++
	}
	return v, nil
}

// Add 保存一家新的 API 供应商。
func (d *Desktop) Add(name, url string) error {
	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()
	return db.AddProvider(context.Background(), config.Provider{Name: strings.TrimSpace(name), URL: strings.TrimSpace(url)})
}

// Rename 只修改供应商显示名称，已有路由仍按稳定 ID 引用。
func (d *Desktop) Rename(id int64, name string) error {
	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()
	return db.RenameProvider(context.Background(), id, strings.TrimSpace(name))
}

// AddKey 为供应商新增一把密钥。env 为真时只保存环境变量名。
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

// Toggle 启用或停用供应商或单把密钥。key 为 0 时操作供应商本身。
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

// Models 查询指定供应商的模型 ID 列表。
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

// Reload 重新读取本地配置，并在网关运行时刷新上游池。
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

// StartChat 启动只走 Chat 协议的单供应商网关。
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

// serve 启动只监听回环地址的桌面网关。调用方必须持有 d.mu。
// 所有来源共用一个监听端口和同一条记账路径。
func (d *Desktop) serve(cfg config.Config, id int64, model string, port int, chatOnly bool, key int64) error {
	return d.serveGateway(cfg, id, model, port, chatOnly, key, false)
}
func (d *Desktop) serveGateway(cfg config.Config, id int64, model string, port int, chatOnly bool, key int64, allowLogin bool) error {
	if d.srv != nil {
		return errors.New("请先停止桌面网关")
	}
	if port < 1024 || port > 65535 {
		return errors.New("端口范围 1024–65535")
	}
	var login *savedLogin
	if id == unifiedRoute {
		if saved := savedCodexLogin(); saved != nil && saved.port == port {
			login = saved
		}
		if len(cfg.Policy.Targets) == 0 && !allowLogin && login == nil {
			return errors.New("请先在供应商同步模型并检查模型可见性")
		}
	} else if len(cfg.Policy.Targets) == 0 && !allowLogin {
		return errors.New("供应商或全部 Key 已停用")
	}
	l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return err
	}
	// 每次启动都生成新的访问密钥，旧启动器不能继续使用上一次的令牌。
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
	// 请求先按客户端令牌分流，再检查 Codex 桌面接入令牌，最后进入共享网关。
	d.live = new(server.LiveMonitor)
	srv := &http.Server{Handler: d.live.Handler(d.clients.handler(d.codexBinding.Handler(h, cfg.GatewayKey))), ReadHeaderTimeout: 10 * time.Second}
	d.shared = h
	d.srv, d.replace, d.stats = srv, replace, stats
	d.route, d.model, d.address, d.token, d.active = id, model, l.Addr().String(), cfg.GatewayKey, len(cfg.Policy.Targets)
	if login != nil && login.token != d.token {
		d.restoreLogin(login)
	}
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

// LiveRequests 仅查询当前桌面监听器的内存快照，不扫描请求历史。
func (d *Desktop) LiveRequests() server.LiveSnapshot {
	d.mu.Lock()
	m := d.live
	d.mu.Unlock()
	return m.Snapshot()
}

// AccessKey 返回本次桌面网关的访问密钥。网关停止后为空。
func (d *Desktop) AccessKey() string { d.mu.Lock(); defer d.mu.Unlock(); return d.token }
func (d *Desktop) clear() (incomplete int) {
	if d.journal != nil {
		d.journal.Close()
		d.journal = nil
	}
	for id := range d.runs {
		if d.dropRun(id) != nil {
			incomplete++
		}
	}
	d.live = nil
	d.tracker = nil
	d.applyGrants(serviceProfile{}, config.Config{})
	d.clearClients()
	d.shared = nil
	d.strategy = ""
	d.planID = ""
	d.account = 0
	d.srv = nil
	d.token = ""
	d.codexBinding.Bind("", "")
	d.active = 0
	d.replace = nil
	return incomplete
}

// Stop 停止桌面网关，等待进行中的请求记账后再关闭写入队列。
func (d *Desktop) Stop() {
	_ = d.StopWithReport()
}

// StopWithReport 供手动停止使用。清理全部入口后再提示，避免暴露文件路径。
func (d *Desktop) StopWithReport() error {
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
	if incomplete := d.clear(); incomplete > 0 {
		return fmt.Errorf("网关已停止，%d 个任务入口的历史保存或临时文件清理未完成，请核对任务历史", incomplete)
	}
	return nil
}

// Edit 修改供应商名称或地址。已有密钥时禁止直接更换地址。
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

// Remove 删除供应商或其中一把密钥。
func (d *Desktop) Remove(id, key int64) error {
	db, err := openStore()
	if err != nil {
		return err
	}
	defer db.Close()
	return errors.Join(db.Remove(id, key), d.refresh(id))
}

// SaveRoute 新增或更新一条别名路由。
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

// DeleteRoute 删除一条别名路由。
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

// CodeBuddyQuota 用页面当场提交的令牌查询企业额度。
func (d *Desktop) CodeBuddyQuota(token string) (codebuddy.Quota, error) {
	return codebuddy.Balance(context.Background(), strings.TrimSpace(token))
}

// StartRoutes 按已保存的别名路由启动网关，并可选择价格或速度策略。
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
