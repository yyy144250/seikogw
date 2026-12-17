# 架构

## 请求管线

```
client ──► auth ──► ratelimit ──► route ──► keypool ──► transform ──► upstream
   ▲                                                                     │
   └──────────────────── stream back (SSE) ◄── accounting ◄───────────────┘
```

1. **auth**：校验客户端持有的虚拟 Key，解析出租户与额度。
2. **ratelimit**：按租户/模型做令牌桶限流。
3. **route**：根据模型名与路由规则选出渠道。
4. **keypool**：从渠道的 Key 池中取出一个可用 Key（加权、冷却、会话亲和）。
5. **transform**：把客户端协议转成上游协议，流式增量也要转。
6. **upstream**：发起请求；一旦开始向客户端输出，失败不再重试。
7. **accounting**：统计 token、耗时、成本，写入日志与指标。

## 分层

```
cmd/seikogw          进程入口
internal/config      配置
internal/server      HTTP 路由与中间件
internal/provider    上游适配器（openai / anthropic / gemini ...）
internal/protocol    统一请求/响应模型与流式事件
internal/router      路由与 fallback
internal/keypool     Key 池与冷却
internal/ratelimit   限流
internal/store       持久化（SQLite/Postgres/Redis）
internal/observability  日志、指标、成本
```

依赖方向单向：`server → router/keypool/ratelimit → provider → protocol`。

## 核心接口

```go
type Provider interface {
    Chat(ctx context.Context, req protocol.Request) (protocol.Stream, error)
}

type Router interface {
    Pick(ctx context.Context, req protocol.Request) (Channel, error)
}

type KeyPool interface {
    Acquire(ctx context.Context, ch Channel) (Key, func(), error)
}
```

## 不变量

- 流式响应一旦向客户端写出第一个字节，就不再重试或切换上游。
- 上游 Key 只在内存与加密存储中出现，日志与响应里必须脱敏。
- 所有超时都由 `context` 传递，客户端断开即取消上游请求。
