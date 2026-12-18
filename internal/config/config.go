package config

import (
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"os"
	"strings"
)

// Config 是网关的运行时配置，全部来自环境变量，便于容器化部署。
type Config struct {
	Policy      Policy
	Listen      string // 网关 HTTP 服务的监听地址，如 127.0.0.1:8080
	GatewayKey  string // 网关密钥，用于校验调用方请求（客户端 Bearer Token）
	UpstreamURL string // 上游服务地址，chat 请求会被转发到这里
	UpstreamKey string // 访问上游服务时使用的密钥
}

// Load 从环境变量读取网关配置，并为监听地址提供默认值。
func Load() Config {
	policy, err := ParsePolicy(os.Getenv("SEIKOGW_POLICY"))
	if err != nil {
		panic(err)
	}
	return Config{Policy: policy,
		Listen:      envOr("SEIKOGW_LISTEN", "127.0.0.1:8080"),
		GatewayKey:  os.Getenv("SEIKOGW_KEY"),
		UpstreamURL: os.Getenv("SEIKOGW_UPSTREAM_URL"),
		UpstreamKey: os.Getenv("SEIKOGW_UPSTREAM_KEY"),
	}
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
	Targets         []Target
	Clients         []Client
	HeaderTimeoutMS int
}

// Target 代表一个上游凭证。Model 和 Scene 为空时匹配任意值。
// Priority 越小越优先，同一优先级按 Weight 分配流量。价格按每百万输入或输出 token 填写。
type Target struct {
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
	for _, t := range p.Targets {
		u, e := url.Parse(t.URL)
		if e != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "https" && u.Scheme != "http") || t.Weight < 0 || t.Weight > 1000000 || t.Priority < 0 || t.InputPerMillion < 0 || t.OutputPerMillion < 0 {
			return Policy{}, errors.New("invalid target")
		}
	}
	return p, nil
}
