# 路线图

## 项目全景

当前已实现单上游透传，并通过了 `/v1/messages` 非流式纯文本适配的端到端测试。下一步实现 OpenAI Chat Completions 到 Anthropic Messages 的 SSE 事件转换。

```mermaid
flowchart TB
    M0["M0 · 单上游透传<br/>已实现：鉴权、SSE、断连取消"]
    M1A["M1 · 非流式文本适配<br/>已验证：Anthropic 请求 → OpenAI 上游 → Anthropic 回复"]
    M1B["M1 · 流式协议适配<br/>下一步：文本增量转换、首段交付、断连取消"]
    M1C["M1 · 扩展协议覆盖<br/>工具调用、用量、错误映射、反向适配和客户端 SDK 验收"]
    M2["M2 · Key 池<br/>加权轮询、429 冷却和有限重试"]
    M3["M3 · 配额与限流<br/>虚拟 Key、额度和令牌桶"]
    M4["M4 · 可观测性<br/>请求日志、首段延迟、Token 和成本"]
    M5["M5 · 路由与容错<br/>按模型选渠道、故障切换和熔断"]

    M0 --> M1A --> M1B --> M1C --> M2 --> M3 --> M4 --> M5
    style M1B fill:#fff2c6,stroke:#a36c00,stroke-width:2px,color:#332400
```

## 请求链路

实线表示已实现的请求和回包，虚线表示待接入的 Messages 流式分支。

```mermaid
flowchart LR
    C["客户端请求"] --> A["网关鉴权"]
    A --> B["/v1/chat/completions"]
    A --> D["/v1/messages"]
    B --> P["ReverseProxy<br/>转发请求，回传 JSON 或 SSE"]
    P <--> U0["OpenAI 兼容上游或 mock"]
    P --> R["客户端接收响应"]

    D --> T["protocol<br/>Anthropic 文本请求转 OpenAI 参数"]
    T --> S["provider<br/>通过 OpenAI SDK 调用上游"]
    S --> U1["OpenAI 兼容上游或 mock"]
    U1 --> J["protocol<br/>普通 JSON 转 Anthropic 回复"]
    U1 -.-> E["待实现：OpenAI chunk 转 Anthropic SSE 事件"]
    J --> R
    E -.-> R
```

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
