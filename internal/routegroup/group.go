// Package routegroup compiles explicit public IDs without persisting credentials.
package routegroup

import (
	"errors"
	"github.com/yyy144250/seikogw/internal/catalog"
	"github.com/yyy144250/seikogw/internal/config"
	"regexp"
)

type Price struct{ Input, Cache, Output float64 }
type Group struct {
	Prices    map[string]Price
	Template  string
	AllowPaid bool
	Name      string
	IDs       []string
}

var valid = regexp.MustCompile("^[a-zA-Z0-9_-]{1,48}$")

func (g Group) ID() string { return "group/" + g.Name }
func (g Group) Model(ms []catalog.Model, hidden map[string]bool) (catalog.Model, error) {
	m := catalog.Model{ID: g.ID(), Name: g.Name, Source: catalog.Source{Label: "路由组"}, Kind: "对话", Chat: true, Responses: true, Messages: true}
	if g.Template != "" && g.Template != "ordered" && g.Template != "primary" {
		return m, errors.New("未知模板")
	}
	if !valid.MatchString(g.Name) || len(g.IDs) < 2 || len(g.IDs) > 32 {
		return m, errors.New("组名限 1–48 位字母、数字、下划线或短横线，请选 2–32 项")
	}
	byID := map[string]catalog.Model{}
	for _, v := range ms {
		if v.Source.Plan != "" || g.AllowPaid && v.Source.Provider > 0 {
			byID[v.ID] = v
		}
	}
	for i, id := range g.IDs {
		v, ok := byID[id]
		delete(byID, id)
		if !ok || hidden[id] || !v.Chat {
			return m, errors.New("成员不可用或重复")
		}
		if g.Template != "ordered" && i > 0 && v.Upstream != m.Upstream {
			return m, errors.New("请选择相同模型")
		}
		if price, ok := g.Prices[id]; ok && (v.Source.Plan != "" || price.Input <= 0 || price.Output <= 0 || price.Cache < 0) {
			return m, errors.New("API 输入输出单价须为正，缓存单价不能为负")
		}
		m.Upstream = v.Upstream
		if i == 0 || v.Context < m.Context {
			m.Context = v.Context
		}
		m.Messages = m.Messages && v.Messages
		m.Responses = m.Responses && v.Responses
	}
	return m, nil
}

// Only compile complete groups. Missing accounts never broaden the route.
func (g Group) Targets(base []config.Target) []config.Target {
	byID := map[string]config.Target{}
	for _, t := range base {
		byID[t.Model] = t
	}
	var out []config.Target
	for i, id := range g.IDs {
		t, ok := byID[id]
		if !ok {
			return nil
		}
		t.Model = g.ID()
		t.Weight = 1
		t.Priority = 0
		if t.ProviderID > 0 {
			if !g.AllowPaid {
				return nil
			}
			t.Priority = 100
			if p, ok := g.Prices[id]; ok {
				t.InputPerMillion = p.Input
				t.CachePerMillion = p.Cache
				t.OutputPerMillion = p.Output
			}
		}
		switch g.Template {
		case "ordered":
			t.Priority += i
		case "primary":
			if i == 0 {
				t.Weight = 3
			}
		}
		out = append(out, t)
	}
	return out
}
