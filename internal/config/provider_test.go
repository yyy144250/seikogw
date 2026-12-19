package config

import (
	"encoding/json"
	"strings"
	"testing"
)

// 一份凭证可以被多条路由引用，导出配置时不能出现读到的真实密钥。
func TestProviderRoutes(t *testing.T) {
	p := Policy{Providers: []Provider{{Name: "home", URL: "https://example.com/v1", KeyEnv: "SEIKOGW_PROVIDER_HOME"}}, Targets: []Target{{Provider: "home", Model: "a"}, {Provider: "home", Model: "b"}}}
	reads := 0
	if err := p.resolveProviders(func(string) string { reads++; return "test-secret" }); err != nil {
		t.Fatal(err)
	}
	if reads != 1 {
		t.Fatal("重复读取密钥")
	}
	for _, route := range p.Targets {
		if route.URL != p.Providers[0].URL || route.UpstreamKey() != "test-secret" {
			t.Fatal("路由绑定失败")
		}
	}
	data, err := json.Marshal(p)
	if err != nil || strings.Contains(string(data), "test-secret") {
		t.Fatal("导出配置失败或包含密钥")
	}
}

func TestProviderValidation(t *testing.T) {
	t.Setenv("SEIKOGW_PROVIDER_EMPTY", "")
	for _, raw := range []string{
		`{"Targets":[{"Provider":"missing"}]}`,
		`{"Providers":[{"Name":"x","URL":"https://a"},{"Name":"x","URL":"https://b"}],"Targets":[{"Provider":"x"}]}`,
		`{"Providers":[{"Name":"x","URL":"https://a"}],"Targets":[{"Provider":"x","URL":"https://b"}]}`,
		`{"Providers":[{"Name":"x","URL":"https://a","KeyEnv":"SEIKOGW_KEY"}],"Targets":[{"Provider":"x"}]}`,
		`{"Providers":[{"Name":"x","URL":"https://a","KeyEnv":"SEIKOGW_PROVIDER_EMPTY"}],"Targets":[{"Provider":"x"}]}`,
	} {
		if _, err := ParsePolicy(raw); err == nil {
			t.Errorf("应拒绝 %s", raw)
		}
	}
	// 本地免密服务和旧版直连配置可以共存。
	p, err := ParsePolicy(`{"Providers":[{"Name":"local","URL":"http://127.0.0.1:11434"}],"Targets":[{"Provider":"local"},{"URL":"https://example.com","Key":"legacy"}]}`)
	if err != nil || p.Targets[0].UpstreamKey() != "" || p.Targets[1].UpstreamKey() != "legacy" {
		t.Fatal("兼容配置失败")
	}
}
