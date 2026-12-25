package extensions

import (
	"errors"
	"io/fs"
	"slices"
)

const builtinPrefix = "seikogw."

// 只保存已启用的内置授权。目录、名称、权限声明和代码均来自当前应用。
type approval struct {
	Digest string   `json:"digest"`
	Grants []string `json:"grants"`
}

func (r *registry) add(e entry) {
	i := e.info
	if !i.Builtin {
		r.Entries = append(r.Entries, e.record())
	} else if i.State == Active {
		r.Builtins[i.ID] = approval{Digest: i.Digest, Grants: i.Grants}
	}
}

// 内置功能需用户主动选择其基本读取权限。预估金额始终单独可选。
func canEnable(i Info, grants []string) bool {
	if !validGrants(i.Manifest, grants) {
		return false
	}
	if i.Builtin {
		for _, p := range []string{UsageSummary, RequestSelected} {
			if slices.Contains(i.Permissions, p) && !slices.Contains(grants, p) {
				return false
			}
		}
	}
	return true
}

// installBuiltins 在加载用户目录前调用。返回值表示是否有失效授权需要从磁盘清除。
func (m *Manager) installBuiltins(root fs.FS, approvals map[string]approval) (bool, error) {
	if root == nil {
		return len(approvals) > 0, nil
	}
	dirs, err := fs.ReadDir(root, ".")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, errors.New("无法读取应用内置扩展列表")
	}
	restored := 0
	for _, dir := range dirs {
		id := builtinPrefix + dir.Name()
		if !dir.IsDir() || !validID(id) {
			continue
		}
		e := builtinEntry(root, dir.Name(), id)
		if a, ok := approvals[id]; ok && e.info.State == Disabled {
			if a.Digest == e.info.Digest && canEnable(e.info, a.Grants) {
				e.info.State = Active
				e.info.Grants = a.Grants
				restored++
			} else {
				e.info.Detail = "内置扩展已更新，请重新确认权限"
			}
		}
		m.entries[id] = e
		m.builtinCount++
	}
	return restored != len(approvals), nil
}

func builtinEntry(root fs.FS, dir, id string) entry {
	i := Info{Manifest: Manifest{ID: id, Name: dir}, Builtin: true, State: Failed}
	sub, err := fs.Sub(root, dir)
	if err != nil {
		i.Detail = "无法读取内置扩展资源"
		return entry{info: i}
	}
	snap, err := readBundle(sub.Open)
	if err != nil {
		if errors.Is(err, ErrIncompatible) {
			i.State = Incompatible
		}
		i.Detail = err.Error()
		return entry{info: i}
	}
	if snap.manifest.ID != id {
		i.Detail = "内置扩展 ID 与资源目录不一致"
		return entry{info: i}
	}
	i.Manifest, i.State, i.Digest = snap.manifest, Disabled, snap.digest
	return entry{info: i, bundle: snap}
}
