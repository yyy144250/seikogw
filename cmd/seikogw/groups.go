package main

import (
	"errors"
	"github.com/yyy144250/seikogw/internal/localfile"
	"github.com/yyy144250/seikogw/internal/routegroup"
	"slices"
)

func (d *Desktop) Groups() ([]routegroup.Group, error) {
	i, _, e := readIndex()
	return i.Groups, e
}
func (d *Desktop) ChangeGroup(g routegroup.Group, remove bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	i, path, e := readIndex()
	if e != nil {
		return e
	}
	n := slices.IndexFunc(i.Groups, func(v routegroup.Group) bool { return v.Name == g.Name })
	if remove {
		if n < 0 {
			return errors.New("组不存在")
		}
		p, _, e := loadService()
		if e != nil {
			return e
		}
		for _, c := range p.Clients {
			if slices.Contains(c.IDs, g.ID()) {
				return errors.New("请先从客户端移除该组")
			}
		}
		for _, r := range d.runs {
			if r.launch.Model == g.ID() {
				return errors.New("请先结束使用此路由组的任务入口")
			}
		}
		for _, l := range d.launch {
			if l.Model == g.ID() {
				return errors.New("请先断开启动器")
			}
		}
		i.Groups = slices.Delete(i.Groups, n, n+1)
		delete(i.Hidden, g.ID())
	} else {
		if n >= 0 {
			return errors.New("组名已存在")
		}
		_, ms, _, e := d.directory()
		if e != nil {
			return e
		}
		if _, e = g.Model(ms, i.Hidden); e != nil {
			return e
		}
		i.Groups = append(i.Groups, g)
	}
	if e = localfile.Write(path, i); e != nil {
		return e
	}
	return d.reloadUnified()
}
