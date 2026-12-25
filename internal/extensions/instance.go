package extensions

import (
	"context"
	"crypto/rand"
	"errors"
	"slices"
)

const maxInstances = 64

var (
	errInactive    = errors.New("扩展尚未启用或已停用")
	errPageMissing = errors.New("请求的扩展页面不存在")
)

// Instance 是宿主用来创建受限页面的内部材料。Token 只保留在宿主，
// 不写入磁盘，也不作为 iframe 的参数、URL、消息内容或日志。
type Instance struct {
	Token    string   `json:"token"`
	JS       string   `json:"js"`
	CSS      string   `json:"css"`
	Manifest Manifest `json:"manifest"`
	Grants   []string `json:"grants"`
}

type instanceLease struct {
	extension string
	ctx       context.Context
	cancel    context.CancelFunc
}

// Start 使用已确认内容的内存快照，不接受页面提交的目录、资源或权限。
func (m *Manager) Start(id, page string) (Instance, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, err := m.find(id)
	if err != nil {
		return Instance{}, err
	}
	if e.info.State != Active {
		return Instance{}, errInactive
	}
	source, ok := e.bundle.pages[page]
	if !ok {
		return Instance{}, errPageMissing
	}
	if len(m.instances) >= maxInstances {
		return Instance{}, errors.New("打开的扩展页面过多，请先关闭不用的页面")
	}
	token := rand.Text()
	ctx, cancel := context.WithCancel(context.Background())
	m.instances[token] = instanceLease{id, ctx, cancel}
	// 工单模板权限只给宿主的模板操作，不授给页面脚本。
	grants := slices.DeleteFunc(slices.Clone(e.info.Grants), func(s string) bool { return s == RequestSelected })
	return Instance{Token: token, JS: source.js, CSS: source.css, Manifest: e.info.Manifest.clone(), Grants: grants}, nil
}

// Allowed 在查询前、返回前各检查一次。空权限只用于确认当前页面仍然有效。
func (m *Manager) Allowed(token, permission string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	session, ok := m.instances[token]
	if !ok {
		return false
	}
	entry := m.entries[session.extension]
	switch permission {
	case "":
		return entry.info.State == Active
	case UsageSummary, UsageCost:
		return entry.info.State == Active && slices.Contains(entry.info.Grants, permission)
	default:
		return false
	}
}

// Context 用于把查询或超时任务绑定到当前实例，失效的令牌直接返回已取消的上下文。
func (m *Manager) Context(token string) context.Context {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.instances[token]; ok {
		return s.ctx
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

func (m *Manager) Stop(token string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.instances[token]; ok {
		s.cancel()
		delete(m.instances, token)
	}
}

// revoke 持锁调用。空 ID 仅用于关闭整个宿主。
func (m *Manager) revoke(id string) {
	for token, s := range m.instances {
		if id == "" || s.extension == id {
			s.cancel()
			delete(m.instances, token)
		}
	}
}

// Action 只取已确认的本地纯文本模板。由宿主在用户主动选择当前记录后填入脱敏证据。
func (m *Manager) Action(id, action string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, err := m.find(id)
	if err != nil {
		return "", err
	}
	if e.info.State != Active {
		return "", errInactive
	}
	template, ok := e.bundle.actions[action]
	if !ok || !slices.Contains(e.info.Grants, RequestSelected) {
		return "", errPermission
	}
	return template, nil
}
