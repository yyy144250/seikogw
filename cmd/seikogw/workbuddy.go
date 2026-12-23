package main

// workbuddy.go 预览、写入并还原 WorkBuddy 的模型配置，只管理本应用接入的条目。

import (
	"crypto/sha256"
	"encoding/json"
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
	"strings"
)

const buddyID = "workbuddy"
const codeID = "codebuddy"

type BuddyState struct {
	Warning        string
	IDs            []string
	Port           int
	Path, Revision string
}

func buddyFile(client string) (string, []byte, error) {
	dir := os.Getenv(strings.ToUpper(client) + "_CONFIG_DIR")
	if dir == "" {
		home, e := os.UserHomeDir()
		if e != nil {
			return "", nil, e
		}
		dir = filepath.Join(home, "."+client)
	}
	if !filepath.IsAbs(dir) {
		return "", nil, errors.New("客户端配置目录需要绝对路径")
	}
	path := filepath.Join(dir, "models.json")
	st, e := os.Lstat(path)
	if os.IsNotExist(e) {
		return path, nil, nil
	}
	if e != nil || !st.Mode().IsRegular() {
		return path, nil, errors.New("无法安全读取 客户端配置")
	}
	data, e := os.ReadFile(path)
	return path, data, e
}
func buddySnapshot(buddyID string) (BuddyState, serviceProfile, string, []byte, error) {
	p, file, e := loadService()
	if e != nil {
		return BuddyState{}, p, file, nil, e
	}
	path, data, e := buddyFile(buddyID)
	g := p.Clients[buddyID]
	if g.Path != "" && path != g.Path {
		e = errors.New("客户端配置目录已变化，请先恢复原目录")
	}
	v := BuddyState{IDs: g.IDs, Port: p.Port, Path: path, Revision: fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%q/%t/%x/%d/%v/%s", path, data != nil, sha256.Sum256(data), p.Port, g.IDs, g.Token))))}
	return v, p, file, data, e
}
func (d *Desktop) WorkBuddyState() (BuddyState, error) { return d.BuddyStatus(buddyID) }
func (d *Desktop) BuddyStatus(buddyID string) (BuddyState, error) {
	if buddyID != codeID && buddyID != "workbuddy" {
		return BuddyState{}, errors.New("未知客户端")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	v, p, _, data, e := buddySnapshot(buddyID)
	if e == nil && len(v.IDs) > 0 {
		if err := checkBuddyFile(p.Clients[buddyID], data, p.Port); err != nil {
			v.Warning = err.Error()
		} else if d.route == unifiedRoute && d.srv != nil {
			cfg, err := d.unified()
			if err != nil || coveredModels(p.Clients[buddyID].scoped(cfg)) != len(v.IDs) {
				v.Warning = "部分模型不可用，请重新同步"
			}
		}
	}
	return v, e
}

// SetWorkBuddy 按用户选择写入 WorkBuddy 模型配置。修订号不匹配时拒绝覆盖。
func (d *Desktop) SetWorkBuddy(ids []string, port int, revision string) error {
	return d.SetBuddy(buddyID, ids, port, revision)
}
func (d *Desktop) SetBuddy(buddyID string, ids []string, port int, revision string) error {
	if buddyID != codeID && buddyID != "workbuddy" {
		return errors.New("未知客户端")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	v, p, file, data, e := buddySnapshot(buddyID)
	if e != nil {
		return e
	}
	if revision != v.Revision {
		return errors.New("客户端配置已变化，请重新预览")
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
				return errors.New("当前为独立网关，请先停止再接入客户端")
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
			return errors.New("尚未接入客户端")
		}
		delete(p.Clients, buddyID)
	}
	original := data
	if buddyID == codeID && len(ids) > 0 {
		if data == nil {
			data = []byte(`{"models":[]}`)
		}
		var root map[string]json.RawMessage
		if json.Unmarshal(data, &root) != nil || root == nil {
			return errors.New("CodeBuddy 配置需要 JSON 对象")
		}
		if _, restricted := root["availableModels"]; restricted {
			return errors.New("CodeBuddy 已限制 availableModels，请先核对原有白名单")
		}
	}
	updated, e := adapter.Render(data, prev, next)
	if e != nil {
		return e
	}
	// Restore byte for byte only while every revision remains ours.
	if len(ids) > 0 {
		g := p.Clients[buddyID]
		if len(before.IDs) == 0 {
			g.Original = original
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
	if len(ids) > 0 && coveredModels(p.Clients[buddyID].scoped(cfg)) != len(ids) {
		return errors.New("部分模型已不可用")
	}
	started := len(ids) > 0 && d.srv == nil
	if started {
		if e = d.serve(cfg, unifiedRoute, "", port, false, 0); e != nil {
			return e
		}
	}
	if e = saveBuddy(buddyID, v, p, file, updated); e != nil {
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
func saveBuddy(buddyID string, v BuddyState, p serviceProfile, file string, updated []byte) error {
	check, old, _, _, e := buddySnapshot(buddyID)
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

func checkBuddyFile(g clientGrant, data []byte, port int) error {
	var root struct{ Models json.RawMessage }
	if json.Unmarshal(data, &root) == nil {
		data = root.Models
	}
	var rows []struct{ ID, URL, Vendor string }
	if json.Unmarshal(data, &rows) != nil {
		return errors.New("模型文件格式异常")
	}
	for _, id := range g.IDs {
		n := 0
		for _, m := range rows {
			if m.ID == id {
				if m.URL != fmt.Sprintf("http://127.0.0.1:%d/v1/chat/completions", port) || m.Vendor != "SeikoGW" {
					return errors.New("模型来源已变更")
				}
				n++
			}
		}
		if n != 1 {
			return errors.New("已同步模型缺失或重复")
		}
	}
	return nil
}
