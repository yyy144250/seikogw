package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	models "github.com/yyy144250/seikogw/internal/catalog"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/yyy144250/seikogw/internal/localfile"
	"github.com/yyy144250/seikogw/internal/routegroup"
)

// Snapshot references existing local slots. Never include grants, credentials or request history.
type catalogBackup struct {
	Prices  map[string]models.Price
	Version int
	At      int64
	Hidden  map[string]bool
	Groups  []routegroup.Group
}
type BackupView struct {
	Revision, Summary, Path string
	Paid                    int
}

func snapshot(i index) catalogBackup {
	return catalogBackup{i.Prices, 1, time.Now().Unix(), i.Hidden, i.Groups}
}
func (d *Desktop) BackupCatalog() (BackupView, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	i, path, e := readIndex()
	if e != nil {
		return BackupView{}, e
	}
	b := snapshot(i)
	suffix := fmt.Sprintf(".%d.backup.json", time.Now().UnixNano())
	if e = localfile.Write(path+suffix, b); e != nil {
		return BackupView{}, e
	}
	return backupView(b, path+suffix), nil
}
func backupView(b catalogBackup, path string) BackupView {
	prices := fmt.Sprintf("覆盖手动单价（%d 项）", len(b.Prices))
	if b.Prices == nil {
		prices = "旧版备份，保留当前单价"
	}
	data, _ := json.Marshal(b)
	v := BackupView{Revision: fmt.Sprintf("%x", sha256.Sum256(data)), Path: path, Summary: fmt.Sprintf("%s · %d 个路由组 · %d 个隐藏项 · %s", time.Unix(b.At, 0).Format("2006-01-02 15:04:05"), len(b.Groups), len(b.Hidden), prices)}
	for _, g := range b.Groups {
		if g.AllowPaid {
			v.Paid++
		}
	}
	return v
}
func (d *Desktop) InspectCatalog() (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	i, ms, _, e := d.directory()
	if e != nil {
		return "", e
	}
	p, _, e := loadService()
	if e != nil {
		return "", e
	}
	visible := map[string]bool{}
	for _, m := range ms {
		if !i.Hidden[m.ID] {
			visible[m.ID] = true
		}
	}
	missing := 0
	for _, c := range p.Clients {
		for _, id := range c.IDs {
			if !visible[id] {
				missing++
			}
		}
	}
	return fmt.Sprintf("%s · %d 个可见模型及组 · %d 个客户端绑定 · %d 项引用失效", version, len(visible), len(p.Clients), missing), nil
}
func (d *Desktop) RestoreCatalog(stamp, revision string) (BackupView, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	var view BackupView
	i, path, e := readIndex()
	if e != nil {
		return view, e
	}
	if !backupStamp.MatchString(stamp) {
		return view, errors.New("请填写备份文件名中的时间编号")
	}
	file := path + "." + stamp + ".backup.json"
	var b catalogBackup
	if e = localfile.Read(file, &b); e != nil {
		return view, e
	}
	if b.Version != 1 || b.Hidden == nil || b.At <= 0 {
		return view, errors.New("备份不存在或版本不兼容")
	}
	for id, p := range b.Prices {
		if !strings.HasPrefix(id, "api/") || !p.Valid() {
			return view, errors.New("备份中的模型单价无效，未恢复")
		}
	}
	view = backupView(b, file)
	if revision == "" {
		return view, nil
	}
	if view.Revision != revision {
		return view, errors.New("备份已变更，请重新预览")
	}
	p, _, e := loadService()
	if e != nil {
		return view, e
	}
	if d.srv != nil || len(p.Clients) > 0 || len(d.launch) > 0 {
		return view, errors.New("请先断开已绑定客户端并停止网关")
	}
	_, ms, _, e := d.directory()
	if e != nil {
		return view, e
	}
	seen := map[string]bool{}
	for _, g := range b.Groups {
		if seen[g.ID()] {
			return view, errors.New("备份中有重复路由组")
		}
		seen[g.ID()] = true
		if _, e = g.Model(ms, b.Hidden); e != nil {
			return view, e
		}
	}
	if e = localfile.Write(fmt.Sprintf("%s.%d.backup.json", path, time.Now().UnixNano()), snapshot(i)); e != nil {
		return view, e
	}
	if b.Prices != nil {
		i.Prices = b.Prices
	}
	i.Hidden, i.Groups = b.Hidden, b.Groups
	return view, localfile.Write(path, i)
}

var backupStamp = regexp.MustCompile("^[0-9]{19}$")

func (d *Desktop) CatalogBackups() ([]string, error) {
	_, path, e := readIndex()
	if e != nil {
		return nil, e
	}
	files, e := os.ReadDir(filepath.Dir(path))
	if os.IsNotExist(e) {
		return []string{}, nil
	}
	if e != nil {
		return nil, e
	}
	var out []string
	for _, f := range files {
		stamp := strings.TrimSuffix(strings.TrimPrefix(f.Name(), filepath.Base(path)+"."), ".backup.json")
		if backupStamp.MatchString(stamp) && f.Name() == filepath.Base(path)+"."+stamp+".backup.json" {
			out = append(out, stamp)
		}
	}
	slices.Reverse(out)
	return out, nil
}
