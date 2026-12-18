# 架构

## 网关连接客户端和上游

`seikogw` 接收客户端的 HTTP 请求，再向配置的上游发送 HTTP 请求。当前上游使用 OpenAI 兼容接口。Anthropic 客户端可通过 `/v1/messages` 接入，网关负责翻译请求和响应。

```mermaid
flowchart LR
    C["curl、Claude Code 或其他 API 客户端"] --> G["seikogw<br/>HTTP 服务端 + 上游 HTTP 客户端"]
    G --> U["OpenAI 兼容上游"]
    G --> M["本地 mock"]
```

## 启动流程

`make run` 执行 `go run ./cmd/seikogw`。主 goroutine 初始化网关后等待退出信号，另一个 goroutine 监听端口。

```mermaid
flowchart TD
    A["make run"] --> B["main()"]
    B --> C["config.Load() 读取环境变量"]
    C --> D["server.New(cfg) 创建 gateway 并注册路由"]
    D --> E["构造 http.Server"]
    E --> F["启动 HTTP goroutine"]
    E --> G["主 goroutine 等待 SIGINT 或 SIGTERM"]
    F --> H["ListenAndServe() 接收请求"]
    G --> I["Shutdown() 关闭监听并等待活动请求结束"]
```

## 请求共享的网关状态

```mermaid
flowchart LR
    R1["请求 1"] --> G["同一个 gateway"]
    R2["请求 2"] --> G
    RN["后续请求"] --> G
    G --> A["gate · 鉴权、限流和额度"]
    G --> P["pool · 上游权重和冷却状态"]
    G --> C["http.Client · 复用上游连接"]
    G --> S["stats · 请求与用量统计"]
    G --> K["admin · 管理接口凭证"]
```

## 当前请求管线

```mermaid
flowchart TD
    A["POST /v1/chat/completions、/v1/responses 或 /v1/messages"] --> B["g.handle：校验客户端 Key 并读取请求"]
    B --> C{"请求是 Messages？"}
    C -->|是| D["MessagesToChat：转换请求体和上游路径"]
    C -->|否| E["沿用原生请求体和路径"]
    D --> F["检查限流并扣除一次请求额度"]
    E --> F
    F --> G["pool.pick：按模型和场景选择上游"]
    G --> H["http.Client.Do：使用上游凭证发送请求"]
    H -->|网络错误、429 或 5xx| G
    H -->|成功响应| I{"上游返回 SSE？"}
    I -->|否| J["forwardJSON：回传或转换 JSON"]
    I -->|是| K["forwardStream：透传或转换 SSE"]
    J --> L["客户端收到响应"]
    K --> L
    J --> M["处理结束时记录请求统计"]
    K --> M
```

重试只会选取这次请求尚未尝试的候选。拿到成功响应并进入回传后，这条响应由选定的上游继续完成。

## SSE 读取与转换

```mermaid
flowchart TD
    A["forwardStream 读取上游字节"] --> B["feed 按空行拼出完整事件"]
    B -->|JSON| C["解码为 protocol.Chunk"]
    C --> D["record.read 记录用量和首段耗时"]
    D -->|Messages| E["Stream.Push 转成 Anthropic 事件"]
    E --> F["emit 写出 event 和 data，再 Flush"]
    B -->|Messages 收到 DONE| G["Stream.End 关闭内容块并发送 message_stop"]
    A -->|Messages 处理出错| H["Stream.Fail 写出 SSE error 事件"]
```

原生 Chat 和 Responses 请求会直接回传读到的字节，同时解析事件以记录统计。

## 本地 mock 调用时序

```mermaid
sequenceDiagram
    participant C as curl 客户端
    participant G as seikogw（8080）
    participant U as mock（9090）
    C->>G: POST /v1/chat/completions
    G->>G: 鉴权、检查额度并选择上游
    G->>U: 使用上游凭证发送请求
    U-->>G: SSE 首段
    G-->>C: 立即回传首段
    alt 客户端保持连接
        U-->>G: 30 秒后发送 DONE
        G-->>C: 回传 DONE
    else 客户端提前断开
        C-xG: 关闭连接
        G-xU: 取消上游请求
    end
    G->>G: 记录本次请求
```

## 规划中的请求管线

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

## 规划中的分层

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

## 规划中的核心接口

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
