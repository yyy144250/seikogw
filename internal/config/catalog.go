package config

// catalog.go 把数据库中的服务商和启用凭证展开成运行时路由，停用后不会回退到旧配置。

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// SavedProvider 是数据库中的服务商及其凭证清单。与旧版环境配置分开，避免缺省布尔值改变旧配置行为。
type SavedProvider struct {
	ID      int64    // 供应商稳定 ID
	Name    string   // 显示名称
	URL     string   // 上游地址
	Enabled bool     // 供应商总开关。关闭后其全部密钥都不参与选路
	Keys    []KeyRef // 该供应商下的密钥引用
}

// KeyRef 的本地明文不参与 JSON 序列化。
type KeyRef struct {
	ID         int64  // 密钥稳定 ID
	Name       string // 用户备注名
	Source     string // env 表示环境变量，local 表示本机明文，pending 表示待补填
	Ref        string // 环境变量名或本地引用，不是密钥原文
	localValue string // 仅存在于内存中的本地密钥
	localURL   string // 保存本地密钥时绑定的上游地址
	Enabled    bool   // 单把密钥开关
}

// WithLocalValue 附上仅存在于内存中的本地密钥和绑定地址。
func (k KeyRef) WithLocalValue(value, url string) KeyRef {
	k.localValue, k.localURL = value, url
	return k
}

// bindCatalog 按名称或稳定 ID 查找本地服务商。未引用的记录不读取密钥。
func (p *Policy) bindCatalog(saved []SavedProvider) error {
	byName := make(map[string]SavedProvider)
	byID := make(map[int64]SavedProvider)
	for _, row := range saved {
		byName[row.Name] = row
		byID[row.ID] = row
	}
	inline := make(map[string]bool)
	for _, v := range p.Providers {
		inline[v.Name] = true
	}
	cache := make(map[[2]int64][]credential)
	var routes []Target
	for _, t := range p.Targets {
		if t.ProviderID < 0 || t.ProviderID != 0 && t.Provider != "" {
			return errors.New("choose Provider or ProviderID")
		}
		row, found := byName[t.Provider]
		if t.ProviderID != 0 {
			row, found = byID[t.ProviderID]
			if !found {
				return errors.New("unknown ProviderID")
			}
		}
		if !found {
			// 仍交给旧的解析器处理直接 URL 和策略中内联的 Providers。
			routes = append(routes, t)
			continue
		}
		if inline[row.Name] {
			return errors.New("duplicate provider name")
		}
		if t.URL != "" || t.Key != "" {
			return errors.New("cannot override saved provider URL or Key")
		}
		if !row.Enabled {
			continue
		}
		if t.AccountID != 0 {
			// 锁定一把密钥时，只保留这一把且必须已启用、已填写。
			keys := row.Keys
			row.Keys = nil
			for _, k := range keys {
				if k.ID == t.AccountID && k.Enabled && k.Source != "pending" {
					row.Keys = []KeyRef{k}
					break
				}
			}
			if len(row.Keys) == 0 {
				continue
			}
		}
		// 同一供应商加同一把密钥只解析一次，避免每条路由重复读环境变量。
		slot := [2]int64{row.ID, t.AccountID}
		keys, ok := cache[slot]
		if !ok {
			var err error
			keys, err = row.activeKeys()
			if err != nil {
				return err
			}
			cache[slot] = keys
		}
		// 每把可用凭证产生一个独立的轮询候选，继承原路由的模型、权重与价格。
		for _, key := range keys {
			t.ProviderID = row.ID
			t.Provider = ""
			t.URL = row.URL
			t.providerKey = key.value
			t.Source = APISource(row.ID, key.id)
			routes = append(routes, t)
		}
	}
	p.Targets = routes
	return nil
}

// credential 是解析后的一把可用密钥。value 只存在于内存，不写入日志或页面。
type credential struct {
	id    int64  // 密钥稳定 ID。匿名访问时为 0
	value string // 解析后的密钥原文
}

func (p SavedProvider) activeKeys() ([]credential, error) {
	// 只有从未配置凭证的服务商允许匿名访问。全部停用意味着零个候选。
	if len(p.Keys) == 0 {
		return []credential{{}}, nil
	}
	var keys []credential
	for _, k := range p.Keys {
		if !k.Enabled || k.Source == "pending" {
			continue
		}
		var value string
		switch k.Source {
		case "env":
			if !ValidKeyEnv(k.Ref) {
				return nil, errors.New("invalid provider environment reference")
			}
			value = os.Getenv(k.Ref)
		case "local":
			if k.localURL != p.URL {
				return nil, errors.New("local credential URL mismatch")
			}
			value = k.localValue
		default:
			return nil, errors.New("unknown key source")
		}
		if strings.TrimSpace(value) == "" {
			return nil, fmt.Errorf("missing provider API key for provider %d key %d", p.ID, k.ID)
		}
		keys = append(keys, credential{k.ID, value})
	}
	if len(keys) == 0 {
		// 启用中的密钥还没补填时，明确提示用户，而不是静默当成没有候选。
		for _, k := range p.Keys {
			if k.Enabled && k.Source == "pending" {
				return nil, errors.New("请在供应商页面重新填写旧 API Key")
			}
		}
	}
	return keys, nil
}

// DiscoveryKey 只读取清单中第一把启用的凭证，不因其他凭证缺失而阻止查询。
func (p SavedProvider) DiscoveryKey() (string, error) {
	if !p.Enabled {
		return "", errors.New("provider disabled")
	}
	if len(p.Keys) == 0 {
		return "", nil
	}
	for _, k := range p.Keys {
		if k.Enabled && k.Source != "pending" {
			p.Keys = []KeyRef{k}
			keys, err := p.activeKeys()
			if err != nil {
				return "", err
			}
			return keys[0].value, nil
		}
	}
	return "", errors.New("没有可用密钥，请在供应商页面补填或启用 API Key")
}

// DesktopRoute 只绑定界面选中的供应商。不能因空池回退到 CLI 的默认环境配置。
func DesktopRoute(rows []SavedProvider, id int64, model string) (Config, error) {
	if id <= 0 {
		return Config{}, errors.New("请选择供应商")
	}
	p := Policy{Targets: []Target{{ProviderID: id, Model: strings.TrimSpace(model)}}}
	if err := p.bindCatalog(rows); err != nil {
		return Config{}, err
	}
	return Config{Policy: p}, nil
}

// MappedRoutes 把数据库路由和启用凭证展开成网关目标。
func MappedRoutes(rows []SavedProvider, targets []Target) (Config, error) {
	p := Policy{Targets: targets}
	if err := p.bindCatalog(rows); err != nil {
		return Config{}, err
	}
	return Config{Policy: p}, nil
}
