// Package catalog describes public model IDs independently of transport and credentials.
package catalog

// catalog.go 为每个来源生成稳定的对外模型 ID。改名或新增同名模型都不会改写已有 ID。

import (
	"fmt"
	"github.com/yyy144250/seikogw/internal/config"
	"regexp"
	"strings"
)

// Source 标识模型目录中的一个凭证来源。API 与订阅不能混用同一组字段。
type Source struct {
	Provider int64  // API 供应商 ID。订阅来源为 0
	Key      int64  // API 密钥 ID。订阅来源为 0
	Plan     string // 订阅配置 ID。API 来源为空
	Label    string // 页面展示用名称
}

// Prefix 返回该来源的模型 ID 前缀，用来区分不同账号下的同名模型。
func (s Source) Prefix() string {
	if s.Plan != "" {
		return "chatgpt/" + config.PlanSource(s.Plan).Account
	}
	return fmt.Sprintf("api/%d/%d", s.Provider, s.Key)
}

type Model struct {
	ID        string // 对外稳定模型 ID，包含来源前缀
	Name      string // 展示名，通常等于上游模型名
	Upstream  string // 发给上游的真实模型名
	Source    Source // 该模型所属来源
	Context   int    // 已知上下文窗口。0 表示未声明
	Chat      bool   // 网关是否允许用 Chat 入口访问
	Responses bool   // 网关是否允许用 Responses 入口访问
	Messages  bool   // 网关是否允许用 Messages 入口访问
}

var valid = regexp.MustCompile("^[a-zA-Z0-9_./:@+-]+$")

// Build 为来源下的模型名生成稳定 ID。改名或第二个账号出现同名模型时，不能改写已有 ID。
func Build(s Source, names []string) []Model {
	out := []Model{}
	if s.Plan == "" && (s.Provider <= 0 || s.Key <= 0) || s.Plan != "" && (s.Provider != 0 || s.Key != 0) {
		return out
	}
	seen := map[string]bool{}
	for _, n := range names {
		id := s.Prefix() + "/" + n
		if !valid.MatchString(n) || strings.HasPrefix(n, "-") || len(id) > 160 || seen[n] {
			continue
		}
		seen[n] = true
		// 订阅模型不开放 Messages 入口。这里描述的是网关能力，不是上游探测结果。
		m := Model{ID: id, Name: n, Upstream: n, Source: s, Chat: true, Responses: true, Messages: s.Plan == ""}
		if n == "hy4" || n == "hy4-flash" {
			m.Context = 1024000
		}
		out = append(out, m)
	}
	return out
}
