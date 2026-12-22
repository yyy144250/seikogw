package main

// workbuddy.go 预览、写入并还原 WorkBuddy 的模型配置，只管理本应用接入的条目。

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"github.com/yyy144250/seikogw/internal/agent"
	"github.com/yyy144250/seikogw/internal/agent/workbuddy"
	models "github.com/yyy144250/seikogw/internal/catalog"
	"github.com/yyy144250/seikogw/internal/distribution"
	"github.com/yyy144250/seikogw/internal/localfile"
	"net"
	"os"
	"path/filepath"
	"strconv"
)

const buddyID = "workbuddy"

type BuddyState struct {
	IDs      []string // 当前接入的模型 ID。未接入时为空
	Port     int      // 接入时使用的网关端口
	Path     string   // WorkBuddy 配置文件路径
	Revision string   // 配置内容摘要，写入前用来确认未被外部修改
}

func buddyFile() (string, []byte, error) {
	dir := os.Getenv("WORKBUDDY_CONFIG_DIR")
	if dir == "" {
		home, e := os.UserHomeDir()
		if e != nil {
			return "", nil, e
		}
		dir = filepath.Join(home, ".workbuddy")
	}
	if !filepath.IsAbs(dir) {
		return "", nil, errors.New("WorkBuddy 配置目录需要绝对路径")
	}
	path := filepath.Join(dir, "models.json")
	st, e := os.Lstat(path)
	if os.IsNotExist(e) {
		return path, nil, nil
	}
	if e != nil || !st.Mode().IsRegular() {
		return path, nil, errors.New("无法安全读取 WorkBuddy 配置")
	}
	data, e := os.ReadFile(path)
	return path, data, e
}
func buddySnapshot() (BuddyState, serviceProfile, string, []byte, error) {
	p, file, e := loadService()
	if e != nil {
		return BuddyState{}, p, file, nil, e
	}
	path, data, e := buddyFile()
	g := p.Clients[buddyID]
	if g.Path != "" && path != g.Path {
		e = errors.New("WorkBuddy 配置目录已变化，请先恢复原目录")
	}
	v := BuddyState{IDs: g.IDs, Port: p.Port, Path: path, Revision: fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%q/%t/%x/%d/%v/%s", path, data != nil, sha256.Sum256(data), p.Port, g.IDs, g.Token))))}
	return v, p, file, data, e
}

// WorkBuddyState 返回 WorkBuddy 当前接入的模型、端口和配置修订号。
func (d *Desktop) WorkBuddyState() (BuddyState, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	v, _, _, _, e := buddySnapshot()
	return v, e
}

// SetWorkBuddy 按用户选择写入 WorkBuddy 模型配置。修订号不匹配时拒绝覆盖。
func (d *Desktop) SetWorkBuddy(ids []string, port int, revision string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	v, p, file, data, e := buddySnapshot()
	if e != nil {
		return e
	}
	if revision != v.Revision {
		return errors.New("WorkBuddy 配置已变化，请重新预览")
	}
	prev := agent.Binding{URL: fmt.Sprintf("http://127.0.0.1:%d/v1/chat/completions", p.Port)}
	for _, id := range v.IDs {
		prev.Models = append(prev.Models, models.Model{ID: id})
	}
	next := agent.Binding{}
	adapter := workbuddy.Adapter{}
	before := p.Clients[buddyID]
	if len(ids) > 0 {
		if d.srv != nil {
			if d.route != unifiedRoute {
				return errors.New("当前为独立网关，请先停止再接入 WorkBuddy")
			}
			_, s, _ := net.SplitHostPort(d.address)
			port, _ = strconv.Atoi(s)
		}
		if e = checkServicePort(p, port); e != nil {
			return e
		}
		i, ms, _, e := d.directory()
		if e != nil {
			return e
		}
		var visible []models.Model
		for _, m := range ms {
			if !i.Hidden[m.ID] {
				visible = append(visible, m)
			}
		}
		next.Models, e = distribution.Select(adapter.Spec(), visible, ids)
		if e != nil {
			return e
		}
		p.Port = port
		g := p.grant(buddyID, ids)
		g.Path = v.Path
		p.Clients[buddyID] = g
		next.URL = fmt.Sprintf("http://127.0.0.1:%d/v1/chat/completions", port)
		next.Token = g.Token
	} else {
		if len(before.IDs) == 0 {
			return errors.New("尚未接入 WorkBuddy")
		}
		delete(p.Clients, buddyID)
	}
	updated, e := adapter.Render(data, prev, next)
	if e != nil {
		return e
	}
	// Restore byte for byte only while every revision remains ours.
	if len(ids) > 0 {
		g := p.Clients[buddyID]
		if len(before.IDs) == 0 {
			g.Original = data
			g.Exact = true
		} else if before.Applied != sha256.Sum256(data) {
			g.Exact = false
			g.Original = nil
		}
		g.Applied = sha256.Sum256(updated)
		p.Clients[buddyID] = g
	} else if before.Exact && before.Applied == sha256.Sum256(data) {
		updated = before.Original
	}
	cfg, e := d.unified()
	if e != nil && len(ids) > 0 {
		return e
	}
	if len(ids) > 0 && len(p.Clients[buddyID].scoped(cfg).Policy.Targets) != len(ids) {
		return errors.New("部分模型已不可用")
	}
	started := len(ids) > 0 && d.srv == nil
	if started {
		if e = d.serve(cfg, unifiedRoute, "", port, false, 0); e != nil {
			return e
		}
	}
	if e = saveBuddy(v, p, file, updated); e != nil {
		if started {
			d.srv.Close()
			d.clear()
		}
		return e
	}
	if d.srv != nil && d.route == unifiedRoute {
		d.applyGrants(p, cfg)
	}
	return nil
}
func saveBuddy(v BuddyState, p serviceProfile, file string, updated []byte) error {
	check, old, _, _, e := buddySnapshot()
	if e != nil {
		return e
	}
	if check.Revision != v.Revision {
		return errors.New("配置有变化，未覆盖")
	}
	if e = localfile.Write(file, p); e != nil {
		return e
	}
	if updated == nil {
		e = os.Remove(v.Path)
	} else {
		e = localfile.Replace(v.Path, updated)
	}
	if e != nil {
		return errors.Join(e, localfile.Write(file, old))
	}
	return nil
}
