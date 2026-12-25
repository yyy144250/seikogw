package extensions

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/yyy144250/seikogw/internal/localfile"
)

const (
	Active       = "active"
	Disabled     = "disabled"
	Incompatible = "incompatible"
	Failed       = "failed"
	Unavailable  = "unavailable"

	maxExtensions = 32
)

var (
	errClosed   = errors.New("扩展管理器已关闭")
	errRegistry = errors.New("扩展登记文件不可用，未保存本次修改")
	errChanged  = errors.New("扩展文件发生变化，请重新加载并确认")
	errMissing  = errors.New("扩展未注册")
)

// Info 仅给本机管理界面，不能转发给扩展页面。
type Info struct {
	Manifest
	Directory string   `json:"directory"`
	Digest    string   `json:"digest"`
	State     string   `json:"state"`
	Detail    string   `json:"detail"`
	Grants    []string `json:"grants"`
}

type registration struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Directory string   `json:"directory"`
	Digest    string   `json:"digest"`
	Enabled   bool     `json:"enabled"`
	Grants    []string `json:"grants"`
}

type registry struct {
	Version int            `json:"version"`
	Entries []registration `json:"entries"`
}

type entry struct {
	info   Info
	bundle snapshot
}

func (e entry) record() registration {
	x := e.info
	return registration{x.ID, x.Name, x.Directory, x.Digest, x.State == Active, x.Grants}
}

func (m Manifest) clone() Manifest {
	m.Permissions = slices.Clone(m.Permissions)
	m.Contributes.Pages = slices.Clone(m.Contributes.Pages)
	m.Contributes.Actions = slices.Clone(m.Contributes.Actions)
	m.Contributes.Commands = slices.Clone(m.Contributes.Commands)
	return m
}

type Manager struct {
	mu        sync.Mutex
	file      string
	entries   map[string]entry
	instances map[string]instanceLease
	closed    bool
}

// Open 在启动时重新读取每个目录。磁盘上的登记文件只有来源、版本摘要和授权，
// 不保存源码。目录损坏只停用对应扩展，不阻断其他扩展恢复。
func Open(file string) (*Manager, error) {
	reg := registry{Version: 1}
	if !filepath.IsAbs(file) || localfile.Read(file, &reg) != nil || reg.Version != 1 || len(reg.Entries) > maxExtensions {
		return nil, errRegistry
	}
	m := &Manager{file: file, entries: map[string]entry{}, instances: map[string]instanceLease{}}
	dirty := false
	for _, r := range reg.Entries {
		_, exists := m.entries[r.ID]
		if !validID(r.ID) || exists || !label(r.Name, 64) || !filepath.IsAbs(r.Directory) {
			return nil, errRegistry
		}
		e := load(r)
		m.entries[r.ID] = e
		dirty = dirty || r.Enabled && e.info.State != Active
	}
	// 已观察到变更或丢失的目录不能在恢复旧文件并重启后静默取回权限。
	if dirty {
		if err := m.save("", nil); err != nil {
			return nil, err
		}
	}
	return m, nil
}

func load(r registration) entry {
	info := Info{Manifest: Manifest{ID: r.ID, Name: r.Name}, Directory: r.Directory, Digest: r.Digest, State: Disabled}
	snap, err := discover(r.Directory)
	if err == nil && snap.manifest.ID != r.ID {
		err = errors.New("扩展 ID 已改变，请卸载旧登记再重新加载目录")
	}
	if err != nil {
		switch err {
		case errDirectory:
			info.State = Unavailable
		case ErrIncompatible:
			info.State = Incompatible
		default:
			info.State = Failed
		}
		info.Detail = err.Error()
		return entry{info: info}
	}
	info.Manifest = snap.manifest
	info.Digest = snap.digest
	if info.Digest != r.Digest {
		info.Detail = "本地文件已更新，请重新确认权限"
	} else if r.Enabled && validGrants(info.Manifest, r.Grants) {
		info.State = Active
		info.Grants = slices.Clone(r.Grants)
		return entry{info: info, bundle: snap}
	}
	return entry{info: info}
}

func validGrants(manifest Manifest, grants []string) bool {
	for i, p := range grants {
		if !slices.Contains(manifest.Permissions, p) || slices.Contains(grants[:i], p) {
			return false
		}
	}
	return !slices.Contains(grants, UsageCost) || slices.Contains(grants, UsageSummary)
}

func (m *Manager) Preview(dir string) (Info, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.preview(dir)
}
func (m *Manager) preview(dir string) (Info, error) {
	if m.closed {
		return Info{}, errClosed
	}
	dir = filepath.Clean(dir)
	snap, err := discover(dir)
	if err != nil {
		return Info{}, err
	}
	if _, exists := m.entries[snap.manifest.ID]; exists {
		return Info{}, errors.New("相同 ID 的扩展已经注册，请使用重新加载")
	}
	if len(m.entries) >= maxExtensions {
		return Info{}, errors.New("最多注册 32 个本地扩展")
	}
	return Info{Manifest: snap.manifest, Directory: dir, Digest: snap.digest, State: Disabled}, nil
}

func (m *Manager) Register(dir, digest string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	info, err := m.preview(dir)
	if err != nil {
		return err
	}
	if info.Digest != digest {
		return errChanged
	}
	return m.replace(info.ID, &entry{info: info})
}

func (m *Manager) List() []Info {
	m.mu.Lock()
	defer m.mu.Unlock()
	result := make([]Info, 0, len(m.entries))
	for _, e := range m.entries {
		i := e.info
		i.Manifest = i.Manifest.clone()
		i.Grants = slices.Clone(i.Grants)
		result = append(result, i)
	}
	slices.SortFunc(result, func(a, b Info) int { return strings.Compare(a.ID, b.ID) })
	return result
}

func (m *Manager) find(id string) (entry, error) {
	if m.closed {
		return entry{}, errClosed
	}
	e, exists := m.entries[id]
	if !exists {
		return entry{}, errMissing
	}
	return e, nil
}

func (m *Manager) Enable(id, digest string, grants []string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, err := m.find(id)
	if err != nil {
		return err
	}
	if e.info.Digest != digest || e.info.State != Disabled && e.info.State != Active {
		return errChanged
	}
	if !validGrants(e.info.Manifest, grants) {
		return errPermission
	}
	r := e.record()
	r.Enabled = true
	r.Grants = grants
	next := load(r)
	if err := m.replace(id, &next); err != nil {
		return err
	}
	if next.info.State != Active {
		return errChanged
	}
	return nil
}

func (m *Manager) Reload(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, err := m.find(id)
	if err != nil {
		return err
	}
	next := load(e.record())
	return m.replace(id, &next)
}

func (m *Manager) Disable(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, err := m.find(id)
	if err != nil {
		return err
	}
	if e.info.State == Active {
		e.info.State = Disabled
	}
	e.info.Grants = nil
	e.bundle = snapshot{}
	return m.replace(id, &e)
}

func (m *Manager) Uninstall(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, err := m.find(id); err != nil {
		return err
	}
	return m.replace(id, nil)
}

// 必须持锁。先原子写入磁盘，再替换内存状态。nil 只移除登记，不操作源码目录。
func (m *Manager) replace(id string, next *entry) error {
	// 包括内容相同的重载，旧实例都不得再收发消息。
	m.revoke(id)
	if err := m.save(id, next); err != nil {
		return err
	}
	if next == nil {
		delete(m.entries, id)
	} else {
		m.entries[id] = *next
	}
	return nil
}

func (m *Manager) save(id string, next *entry) error {
	reg := registry{Version: 1}
	for k, v := range m.entries {
		if k != id {
			reg.Entries = append(reg.Entries, v.record())
		}
	}
	if next != nil {
		reg.Entries = append(reg.Entries, next.record())
	}
	slices.SortFunc(reg.Entries, func(a, b registration) int { return strings.Compare(a.ID, b.ID) })
	if localfile.Write(m.file, reg) != nil {
		return errRegistry
	}
	return nil
}

func (m *Manager) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closed = true
	m.revoke("")
	clear(m.entries)
}
