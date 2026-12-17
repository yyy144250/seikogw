# seikogw

Seiko Gateway — 一个面向 LLM API 的网关：统一协议、Key 池、路由与可观测。

> 不是 demo：按生产级网关的边界来设计，分阶段落地，每个阶段都有可验证的测试。

## 能力规划

| 阶段 | 内容 | 状态 |
| --- | --- | --- |
| M0 | OpenAI 兼容入口，单上游透传，SSE 原样回传 | 已实现 |
| M1 | 协议适配：Anthropic Messages / OpenAI Responses ↔ 统一内部结构 | 计划中 |
| M2 | Key 池：加权轮询、429 冷却、失败重试（仅未开始输出时） | 计划中 |
| M3 | 虚拟 Key、额度、令牌桶限流 | 计划中 |
| M4 | 请求日志、token/成本统计、指标与看板 | 计划中 |
| M5 | 按模型/场景路由、fallback、熔断 | 计划中 |

详细设计见 [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)，排期见 [docs/ROADMAP.md](docs/ROADMAP.md)。

## 快速开始

```bash
make build
SEIKOGW_UPSTREAM_URL=https://api.openai.com \
  SEIKOGW_UPSTREAM_KEY="$OPENAI_API_KEY" \
  SEIKOGW_KEY=local-gateway-key ./bin/seikogw
curl http://127.0.0.1:8080/healthz
```

网关启动后，把 `<模型ID>` 换成上游支持的模型。`curl -N` 会关闭 curl 的输出缓冲，便于看到事件陆续到达。

```bash
curl -N http://127.0.0.1:8080/v1/chat/completions \
  -H 'Authorization: Bearer local-gateway-key' \
  -H 'Content-Type: application/json' \
  -d '{"model":"<模型ID>","messages":[{"role":"user","content":"你好"}],"stream":true}'
```

## 本地验证 M0

```bash
go test -v ./internal/server -run 'TestChatProxy'
```

测试通过本地 HTTP 连接运行网关和模拟上游。首段测试等客户端读到完整 SSE 事件后才允许上游发送余下内容。断连测试在读到首段后关闭客户端的响应体，并等模拟上游的请求上下文收到取消信号。

## 环境变量

| 变量 | 说明 | 默认值 |
| --- | --- | --- |
| `SEIKOGW_LISTEN` | 监听地址 | `127.0.0.1:8080` |
| `SEIKOGW_KEY` | 客户端访问网关的 Key | 空 |
| `SEIKOGW_UPSTREAM_URL` | 上游 Base URL，支持有无 `/v1` 后缀 | 空 |
| `SEIKOGW_UPSTREAM_KEY` | 上游 API Key | 空 |
