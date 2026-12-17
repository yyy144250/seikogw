# 路线图

## M0 透传

- `POST /v1/chat/completions` 转发到上游
- SSE 逐块回传，不做缓冲
- 客户端断开时取消上游请求
- 验收：用 curl 与官方 SDK 各跑一遍流式请求

## M1 协议适配

- 统一内部请求/响应模型
- Anthropic Messages ↔ OpenAI Chat 双向转换
- 覆盖 system、tools、tool_use 增量、usage、错误码
- 验收：用 Anthropic SDK 作为客户端访问网关

## M2 Key 池

- 加权轮询、429 冷却窗口、健康检查
- 仅在未开始输出时重试
- 验收：mock 上游注入 429/500/慢响应

## M3 配额

- 虚拟 Key、额度、令牌桶限流
- 验收：并发压测下额度不超卖

## M4 可观测

- 结构化日志、TTFT/TPS、token 与成本统计
- 验收：Prometheus 指标可查

## M5 路由

- 按模型/场景路由、fallback、熔断
- 验收：故障注入下自动切换
