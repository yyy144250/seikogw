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
	MaxOutput                             int // 新版界面默认选择，可能低于可选上限。
	OutputLimits                          []int
	Price                                 *models.Price
	Quote                                 string
}

// 预设档位由宿主统一生成并验证。目录未报告时仍有本机上限，
// 目录报告了更小的值时，最后一档允许精确选中该值。
func analysisOutputLimits(capacity int) []int {
	limits := make([]int, 0, 5)
	for _, n := range [...]int{1024, 2048, 4096, 8192, 16384} {
		if capacity > 0 && capacity <= n {
			return append(limits, capacity)
		}
		limits = append(limits, n)
	}
	return limits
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
	modelMaxOutput                            int
}

// 列表只组装目标信息。选中目标的预览与确认才解析该账号的凭证。
func analysisModel(i index, m models.Model, rows []config.SavedProvider, gateway string) (analysisDestination, config.SavedProvider, bool) {
	p, err := chatAccount(i, m, rows)
	if err != nil {
		return analysisDestination{}, config.SavedProvider{}, false
	}
	host, endpoint := analysisEndpoint(p.URL, gateway)
	if host == "" {
		return analysisDestination{}, config.SavedProvider{}, false
	}
	k := p.Keys[0]
	limits := analysisOutputLimits(m.Meta.MaxOutput)
	t := AnalysisTarget{
		Entry: m.ID, Provider: p.Name, Account: fmt.Sprintf("%s #%d", k.Name, k.ID),
		Model: m.Upstream, Host: host,
		MaxOutput: min(4096, limits[len(limits)-1]), OutputLimits: limits,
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
	return analysisDestination{
		target: t, base: p.URL, endpoint: endpoint, keyRef: k.Ref,
		modelVersion: m.Meta.Version, modelMaxOutput: m.Meta.MaxOutput,
	}, p, true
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
		if dest, _, ok := analysisModel(i, m, rows, d.address); ok {
			out = append(out, dest.target)
		}
	}
	return out, nil
}
