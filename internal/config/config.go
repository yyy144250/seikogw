package config

import "os"

// Config 是网关的运行时配置，全部来自环境变量，便于容器化部署。
type Config struct {
	Listen      string // 网关 HTTP 服务的监听地址，如 127.0.0.1:8080
	GatewayKey  string // 网关密钥，用于校验调用方请求（客户端 Bearer Token）
	UpstreamURL string // 上游服务地址，chat 请求会被转发到这里
	UpstreamKey string // 访问上游服务时使用的密钥
}

// Load 从环境变量读取网关配置，并为监听地址提供默认值。
func Load() Config {
	return Config{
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
