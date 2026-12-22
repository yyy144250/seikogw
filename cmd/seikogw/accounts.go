package main

// accounts.go 把网关或探测限制在用户选定的一把密钥上，账号失效时拒绝改用其他额度。

import (
	"context"
	"errors"
	"github.com/yyy144250/seikogw/internal/config"
)

// 每次重载都重新核对归属和开关。指定账号失效时不能悄悄换到另一份额度。
func accountProvider(rows []config.SavedProvider, id, key int64) (config.SavedProvider, error) {
	for _, p := range rows {
		if p.ID != id || !p.Enabled {
			continue
		}
		for _, k := range p.Keys {
			if k.ID == key && k.Enabled && k.Source != "pending" {
				p.Keys = []config.KeyRef{k}
				return p, nil
			}
		}
	}
	return config.SavedProvider{}, errors.New("账号不可用，请检查所属供应商、密钥和启用状态")
}

// AccountModels 只用指定账号查询模型列表。
func (d *Desktop) AccountModels(id, key int64) ([]string, error) {
	rows, e := catalog()
	if e != nil {
		return nil, e
	}
	p, e := accountProvider(rows, id, key)
	if e != nil {
		return nil, e
	}
	return discover(context.Background(), p)
}

// StartAccount 启动只使用一把密钥的网关。
func (d *Desktop) StartAccount(id, key int64, port int) error {
	if key <= 0 || id <= 0 {
		return errors.New("请选择账号")
	}
	return d.start(id, "", port, false, key)
}

// 查询目录和测试模型时遵循同一账号限制，避免将测试费用记到其他账号。
func (d *Desktop) discoveryCatalog(id int64) ([]config.SavedProvider, error) {
	d.mu.Lock()
	key := d.account
	route := d.route
	d.mu.Unlock()
	rows, e := catalog()
	if e != nil || route != id || key == 0 {
		return rows, e
	}
	p, e := accountProvider(rows, id, key)
	if e != nil {
		return nil, e
	}
	return []config.SavedProvider{p}, nil
}
