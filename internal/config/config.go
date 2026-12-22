package config

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
)

// Config 是网关的运行时配置，由环境变量和本地服务商记录组装。
type Config struct {
	Strategy    string
	Policy      Policy
	Listen      string // 网关 HTTP 服务的监听地址，如 127.0.0.1:8080
	GatewayKey  string // 网关密钥，用于校验调用方请求（客户端 Bearer Token）
	UpstreamURL string // 上游服务地址，chat 请求会被转发到这里
	UpstreamKey string // 访问上游服务时使用的密钥
}

// Load 合并持久化的服务商和环境配置。传 nil 时只使用环境变量。
func Load(saved []SavedProvider) (Config, error) {
	return LoadCatalog(saved)
}

// LoadCatalog 将已选的持久化凭证展开成运行时路由。显式策略优先，禁止停用时绕回旧配置。
func LoadCatalog(saved []SavedProvider) (Config, error) {
	raw := os.Getenv("SEIKOGW_POLICY")
	policy, err := parsePolicy(raw, saved)
	if err != nil {
		return Config{}, err
	}
	upstream := ""
	if raw == "" {
		upstream = os.Getenv("SEIKOGW_UPSTREAM_URL")
	}
	return Config{
		Policy:      policy,
		Listen:      envOr("SEIKOGW_LISTEN", "127.0.0.1:8080"),
		GatewayKey:  os.Getenv("SEIKOGW_KEY"),
		UpstreamURL: upstream,
		UpstreamKey: os.Getenv("SEIKOGW_UPSTREAM_KEY"),
	}, nil
}

// envOr 返回环境变量的非空值，变量未设置或为空时使用默认值。
func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// Policy 是可选策略，统一配置上游、客户端和等待响应头的超时时间（毫秒）。
type Policy struct {
	Providers       []Provider
	Targets         []Target
	Clients         []Client
	HeaderTimeoutMS int
}

// Target 定义一条路由。Provider 引用具名服务商，旧配置仍可直接填写 URL 和 Key。
// Model 和 Scene 为空时匹配任意值。
// Priority 越小越优先，同一优先级按 Weight 分配流量。价格按每百万输入或输出 token 填写。
type Target struct {
	AccountID                         int64     `json:"-"`
	Source                            SourceRef `json:"-"`
	ResponsesOnly                     bool
	RequireCompleted                  bool          `json:"-"`
	Driver                            RequestDriver `json:"-"`
	ChatOnly                          bool          // 显式声明仅支持 Chat 的兼容上游。
	ProviderID                        int64
	CachePerMillion                   float64
	UpstreamModel                     string
	Provider                          string
	providerKey                       string
	URL, Key, Model, Scene            string
	Weight, Priority                  int
	InputPerMillion, OutputPerMillion float64
}

// Client 定义一个虚拟 Key。Quota 是进程内总请求额度，RPS 是每秒补充的令牌数，
// 两者为零时分别取消对应限制。Burst 是最多可积累的令牌数，默认 1。
type Client struct {
	Key   string
	Quota int64
	RPS   float64
	Burst int
}

// ParsePolicy 解析可选的 SEIKOGW_POLICY。拒绝未知字段和重复 Key，避免拼写错误让限制失效。
func ParsePolicy(raw string) (Policy, error) {
	return parsePolicy(raw, nil)
}

func parsePolicy(raw string, saved []SavedProvider) (Policy, error) {
	var p Policy
	if raw == "" {
		return p, nil
	}
	d := json.NewDecoder(strings.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(&p); err != nil || d.Decode(new(any)) != io.EOF || len(p.Targets) == 0 || p.HeaderTimeoutMS < 0 || p.HeaderTimeoutMS > 3600000 {
		return Policy{}, errors.New("invalid SEIKOGW_POLICY or missing targets")
	}
	seen := map[string]bool{}
	for _, c := range p.Clients {
		if c.Key == "" || seen[c.Key] || c.Quota < 0 || c.RPS < 0 || c.Burst < 0 {
			return Policy{}, errors.New("invalid or duplicate client")
		}
		seen[c.Key] = true
	}
	if err := p.bindCatalog(saved); err != nil {
		return Policy{}, err
	}
	if err := p.resolveProviders(os.Getenv); err != nil {
		return Policy{}, err
	}
	return p, nil
}

// RequestDriver builds a request for an upstream with its own transport contract.
// Runtime only. It never receives client credentials or a user-specified URL.
type RequestDriver interface {
	Build(context.Context, string, []byte, bool) (*http.Request, error)
}
