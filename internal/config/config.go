// Package config 把环境变量和本地服务商记录组装成网关运行时配置。
package config

// config.go 定义网关监听、访问密钥和可选策略，并从环境变量加载默认值。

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
	Strategy    string // 桌面选路策略：空为加权轮询，cost 为低价优先，speed 为速度优先
	Policy      Policy // 上游、客户端额度和超时等可选策略
	Listen      string // 网关 HTTP 服务的监听地址，如 127.0.0.1:8080
	GatewayKey  string // 网关密钥，用于校验调用方请求（客户端 Bearer Token）
	UpstreamURL string // 未配置策略时使用的上游服务地址
	UpstreamKey string // 未配置策略时访问上游使用的密钥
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
	Providers       []Provider // 策略内联的服务商。与数据库记录重名时拒绝启动
	Targets         []Target   // 可被选中的上游线路
	Clients         []Client   // 虚拟客户端 Key 及其额度。为空时沿用单个网关 Key
	HeaderTimeoutMS int        // 等待上游响应头的毫秒数。0 表示使用默认 60 秒
}

// Target 定义一条路由。Provider 引用具名服务商，旧配置仍可直接填写 URL 和 Key。
// Model 和 Scene 为空时匹配任意值。
// Priority 越小越优先，同一优先级按 Weight 分配流量。价格按每百万输入或输出 token 填写。
type Target struct {
	Relay interface {
		Forward(context.Context, string, []byte) (*http.Response, error)
	} `json:"-"`
	AccountID        int64         `json:"-"` // 绑定的密钥 ID。0 表示使用该供应商全部启用密钥
	Source           SourceRef     `json:"-"` // 统计用来源，不含密钥原文
	ResponsesOnly    bool          // 上游只接受 Responses，入口请求需要先转换
	RequireCompleted bool          `json:"-"` // 流式回复必须出现完成事件，否则按失败记账
	Driver           RequestDriver `json:"-"` // 订阅等特殊出站方式。普通线路为空
	ChatOnly         bool          // 显式声明仅支持 Chat 的兼容上游
	ProviderID       int64         // 数据库中的供应商稳定 ID
	CachePerMillion  float64       // 每百万缓存读取 Token 的美元单价
	UpstreamModel    string        // 发给上游的真实模型名。空则沿用客户端模型名
	Provider         string        // 按名称引用的服务商。与 ProviderID 不能同时填写
	providerKey      string        // 解析后的上游密钥，不进入 JSON
	URL              string        // 上游地址。引用已保存服务商时由绑定过程填写
	Key              string        // 旧配置直接填写的上游密钥
	Model            string        // 客户端请求的模型名或别名。空表示匹配任意模型
	Scene            string        // 仅匹配带相同 X-Seiko-Scene 的请求。空表示不限场景
	Weight           int           // 同优先级内的流量权重，至少为 1
	Priority         int           // 优先级，数字越小越先被选中
	InputPerMillion  float64       // 每百万普通输入 Token 的美元单价
	OutputPerMillion float64       // 每百万输出 Token 的美元单价
}

// Client 定义一个虚拟 Key。Quota 是进程内总请求额度，RPS 是每秒补充的令牌数，
// 两者为零时分别取消对应限制。Burst 是最多可积累的令牌数，默认 1。
type Client struct {
	Key   string  // 客户端访问网关时提交的虚拟 Key
	Quota int64   // 进程内总请求次数上限。0 表示不限制
	RPS   float64 // 每秒补充的请求令牌数。0 表示不限制速率
	Burst int     // 令牌桶最多可积累的请求次数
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
