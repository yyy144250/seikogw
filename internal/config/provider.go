package config

// provider.go 校验服务商名称、地址和环境变量名，避免把网关密码误当成上游密钥。

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
)

// Provider 描述一个 OpenAI 兼容服务。KeyEnv 只保存环境变量名。
// 无需鉴权的本地模型服务可以省略 KeyEnv。
type Provider struct {
	Name   string // 服务商显示名称
	URL    string // OpenAI 兼容上游地址
	KeyEnv string // 保存密钥的环境变量名。免密本地服务可留空
}

// 只允许读取专门留给服务商的环境变量，避免误用网关自身的访问密码。
var providerKeyName = regexp.MustCompile(`^SEIKOGW_PROVIDER_[A-Z0-9_]+$`)

func validBaseURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Hostname() != "" && u.User == nil && !strings.ContainsAny(raw, "?#") &&
		(u.Scheme == "http" || u.Scheme == "https")
}

// Validate 在保存和加载时共用同一套规则。这里只检查密钥变量名，不读取密钥。
func (p Provider) Validate() error {
	if p.Name == "" || strings.TrimSpace(p.Name) != p.Name || !validBaseURL(p.URL) {
		return errors.New("invalid provider name or URL")
	}
	if p.KeyEnv != "" && !ValidKeyEnv(p.KeyEnv) {
		return errors.New("expected SEIKOGW_PROVIDER_* as KeyEnv")
	}
	return nil
}

// resolveProviders 在启动时把服务商名称解析为实际连接信息。
// lookup 是读取密钥的函数。测试可以传入假密钥，后续也能接入系统密钥链。
func (p *Policy) resolveProviders(lookup func(string) string) error {
	// 第一步，按名称建立索引。每个服务商只读取一次密钥。
	type connection struct{ url, key string }
	connections := make(map[string]connection)
	for _, provider := range p.Providers {
		name := provider.Name
		if err := provider.Validate(); err != nil {
			return err
		}
		if _, exists := connections[name]; exists {
			return errors.New("duplicate provider name")
		}
		var key string
		if provider.KeyEnv != "" {
			key = lookup(provider.KeyEnv)
			if strings.TrimSpace(key) == "" {
				return errors.New("missing provider API key in " + provider.KeyEnv)
			}
		}
		connections[name] = connection{provider.URL, key}
	}
	// 第二步，逐条绑定路由。按下标取地址，确保更新的是切片中的原始元素。
	for i := range p.Targets {
		t := &p.Targets[i]
		if t.Provider != "" {
			// 禁止路由覆盖服务商地址，否则可能把密钥发给错误的主机。
			c, ok := connections[t.Provider]
			if !ok {
				return errors.New("unknown provider in target")
			}
			if t.URL != "" || t.Key != "" {
				return errors.New("target with Provider cannot override URL or Key")
			}
			t.URL = c.url
			t.providerKey = c.key
		}
		if !validBaseURL(t.URL) || t.Weight < 0 || t.Weight > 1000000 || t.Priority < 0 || t.InputPerMillion < 0 || t.OutputPerMillion < 0 {
			return errors.New("invalid target")
		}
	}
	return nil
}

// UpstreamKey 供网关构造出站请求。具名服务商的密钥保存在私有字段，避免被 JSON 序列化。
func (t Target) UpstreamKey() string {
	if t.Provider != "" || t.ProviderID > 0 {
		return t.providerKey
	}
	return t.Key
}

// ValidKeyEnv 判断名称是否为允许的服务商环境变量。
func ValidKeyEnv(name string) bool { return providerKeyName.MatchString(name) }
