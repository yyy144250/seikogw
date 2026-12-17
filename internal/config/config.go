package config

import "os"

// Config 是网关的运行时配置，全部来自环境变量，便于容器化部署。
type Config struct {
	Listen      string
	GatewayKey  string
	UpstreamURL string
	UpstreamKey string
}

func Load() Config {
	return Config{
		Listen:      envOr("SEIKOGW_LISTEN", "127.0.0.1:8080"),
		GatewayKey:  os.Getenv("SEIKOGW_KEY"),
		UpstreamURL: os.Getenv("SEIKOGW_UPSTREAM_URL"),
		UpstreamKey: os.Getenv("SEIKOGW_UPSTREAM_KEY"),
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
