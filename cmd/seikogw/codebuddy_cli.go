package main

import (
	"errors"
	"fmt"
	"slices"
)

func (d *Desktop) CodeBuddyCommand(id, revision string) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	v, p, _, data, e := buddySnapshot(codeID)
	if e != nil {
		return "", e
	}
	if v.Revision != revision || !slices.Contains(v.IDs, id) || d.srv == nil || d.route != unifiedRoute {
		return "", errors.New("请检查统一网关和 CodeBuddy 配置")
	}
	if e = checkBuddyFile(p.Clients[codeID], data, v.Port); e != nil {
		return "", e
	}
	cfg, e := d.unified()
	if e != nil {
		return "", e
	}
	for _, t := range cfg.Policy.Targets {
		if t.Model == id {
			return fmt.Sprintf("codebuddy --model %s", quote(id)), nil
		}
	}
	return "", errors.New("模型已不可用")
}
