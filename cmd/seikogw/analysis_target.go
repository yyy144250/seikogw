package main

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"

	models "github.com/yyy144250/seikogw/internal/catalog"
	"github.com/yyy144250/seikogw/internal/codebuddy"
	"github.com/yyy144250/seikogw/internal/config"
)

// AnalysisTarget 只在桌面端展示。账号备注与主机用于核对目的地，不放入提问。
type AnalysisTarget struct {
	Entry, Provider, Account, Model, Host string
	MaxOutput                             int
	Price                                 *models.Price
	Quote                                 string
}

// 仅使用标准 Chat Completions，明文 HTTP 仅供本机回环服务。
func analysisEndpoint(base, gateway string) (host, endpoint string) {
	u, err := url.Parse(base)
	if err != nil || u.Hostname() == "" || u.User != nil || strings.ContainsAny(base, "?#") || codebuddy.Match(base) {
		return "", ""
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && net.ParseIP(u.Hostname()).IsLoopback()) {
		return "", ""
	}
	if gateway != "" && u.Host == gateway {
		return "", ""
	}
	return u.Scheme + "://" + u.Host, strings.TrimSuffix(strings.TrimRight(base, "/"), "/v1") + "/v1/chat/completions"
}

type analysisDestination struct {
	target                                    AnalysisTarget
	base, endpoint, key, keyRef, modelVersion string
}

// 选择、预览、确认共用同一条只读目录路径。绝不触发 SyncSource 或探测。
func analysisModel(i index, m models.Model, rows []config.SavedProvider, gateway string) (analysisDestination, bool) {
	p, err := chatAccount(i, m, rows)
	if err != nil {
		return analysisDestination{}, false
	}
	host, endpoint := analysisEndpoint(p.URL, gateway)
	if host == "" {
		return analysisDestination{}, false
	}
	// chatAccount 已将 p.Keys 限制为唯一指定账号。
	key, err := p.DiscoveryKey()
	if err != nil || key == "" || strings.ContainsAny(key, "\r\n\x00") {
		return analysisDestination{}, false
	}
	k := p.Keys[0]
	t := AnalysisTarget{Entry: m.ID, Provider: p.Name, Account: fmt.Sprintf("%s #%d", k.Name, k.ID), Model: m.Upstream, Host: host, MaxOutput: 1024}
	if n := m.Meta.MaxOutput; n > 0 {
		t.MaxOutput = min(n, t.MaxOutput)
	}
	if price := m.Meta.Price; price != nil && price.Valid() {
		t.Price = price
		t.Quote = "目录报价"
		if m.Meta.Local {
			t.Quote = "本地设置"
		} else if m.Meta.ReferencePrice {
			t.Quote = "参考报价"
		}
	}
	return analysisDestination{t, p.URL, endpoint, key, k.Ref, m.Meta.Version}, true
}

func (d *Desktop) AnalysisTargets() ([]AnalysisTarget, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	i, ms, rows, err := d.directory()
	if err != nil {
		return nil, errors.New("无法读取本机模型目录")
	}
	out := []AnalysisTarget{}
	for _, m := range ms {
		if dest, ok := analysisModel(i, m, rows, d.address); ok {
			out = append(out, dest.target)
		}
	}
	return out, nil
}
