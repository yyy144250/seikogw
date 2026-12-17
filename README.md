# seikogw

Seiko Gateway — 一个面向 LLM API 的网关：统一协议、Key 池、路由与可观测。

> 不是 demo：按生产级网关的边界来设计，分阶段落地，每个阶段都有可验证的测试。

## 能力规划

| 阶段 | 内容 | 状态 |
| --- | --- | --- |
| M0 | OpenAI 兼容入口，单上游透传，SSE 原样回传 | 进行中 |
| M1 | 协议适配：Anthropic Messages / OpenAI Responses ↔ 统一内部结构 | 计划中 |
| M2 | Key 池：加权轮询、429 冷却、失败重试（仅未开始输出时） | 计划中 |
| M3 | 虚拟 Key、额度、令牌桶限流 | 计划中 |
| M4 | 请求日志、token/成本统计、指标与看板 | 计划中 |
| M5 | 按模型/场景路由、fallback、熔断 | 计划中 |

详细设计见 [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)，排期见 [docs/ROADMAP.md](docs/ROADMAP.md)。

## 快速开始

```bash
make build
SEIKOGW_UPSTREAM_URL=https://api.openai.com SEIKOGW_UPSTREAM_KEY=sk-... ./bin/seikogw
curl http://127.0.0.1:8080/healthz
```

## 环境变量

| 变量 | 说明 | 默认值 |
| --- | --- | --- |
| `SEIKOGW_LISTEN` | 监听地址 | `127.0.0.1:8080` |
| `SEIKOGW_KEY` | 客户端访问网关的 Key | 空 |
| `SEIKOGW_UPSTREAM_URL` | 上游 Base URL | 空 |
| `SEIKOGW_UPSTREAM_KEY` | 上游 API Key | 空 |
