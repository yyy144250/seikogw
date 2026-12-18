# seikogw

Seiko Gateway — 一个面向 LLM API 的网关：统一协议、Key 池、路由与可观测。

> 不是 demo：按生产级网关的边界来设计，分阶段落地，每个阶段都有可验证的测试。

## 能力规划

| 阶段 | 内容 | 状态 |
| --- | --- | --- |
| M0 | OpenAI 兼容入口，单上游透传，SSE 原样回传 | 已实现 |
| M1 | Messages 文本、工具、流式转换到 Chat，Responses 原生转发 | 部分实现 |
| M2 | 加权轮询、429 冷却、响应前重试、被动健康探测 | 单进程版 |
| M3 | 虚拟 Key、请求次数额度、令牌桶限流 | 单进程版 |
| M4 | JSON 日志、用量与费用估算、Prometheus 指标、看板 | 单进程版 |
| M5 | 按模型和场景筛选、优先级切换、熔断 | 单进程版 |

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

## 跟着一次请求读代码

1. 从 [server.go](internal/server/server.go) 的 New 开始。三个 POST 入口共用一个 gateway，所以同一客户端换接口也会消耗同一份额度。
2. 打开 [chat.go](internal/server/chat.go) 的 handle。先验身份，解析请求，再扣一次额度。进入 for 循环后，即使上游返回 429，切换到备用 Key 也不会重复扣减。无匹配渠道或最终失败也消耗这次额度。
3. 查看 [auth.go](internal/server/auth.go) 的 check。Quota 限制总次数，RPS 限制长期速率，Burst 允许短时突发。例如 RPS 为 2、Burst 为 4 时，满桶能立即发 4 次，之后每半秒恢复一次。
4. 查看 [pool.go](internal/server/pool.go) 的 pick 和 finish。先匹配 model 和客户端提供的 X-Seiko-Scene，再选数字最小的优先级组。组内按权重轮询。场景头只做路由，不能作为权限证明。429 优先采用 Retry-After，默认冷却 30 秒。连续三次服务端失败后暂停 30 秒，到期用下一次请求探测恢复。
5. 查看 [messages.go](internal/protocol/messages.go) 和 [stream.go](internal/protocol/stream.go)。Messages 的 system 被放进 Chat 消息列表首位。流式返回时，Push 逐段发送内容，End 在上游正常结束后补发用量和结束事件。当前支持常见文本和工具块，暂不覆盖图片、思考块等扩展。Responses 需要上游原生支持。
6. 查看 [metrics.go](internal/server/metrics.go)。TTFT 统计到首个非空 Chat 文本或工具片段的时间，非流式请求等到完整响应。日志 TPS 为输出 token 数除以请求总秒数。费用按上游报告的用量和配置单价估算，缺少用量或价格时为零，不能用作结算。Chat 流式请求可传 stream_options.include_usage 获取用量。

## 可选的多上游策略

下例需自行替换本地上游地址和示例密钥。设置 SEIKOGW_POLICY 后 Targets 替代单上游配置。Clients 非空时它决定模型访问权限，SEIKOGW_KEY 单独用于管理接口。两类凭证都没配置时模型入口允许匿名调用。状态仅存内存，重启清空，多实例之间不共享。

```sh
export SEIKOGW_KEY=local-admin
export SEIKOGW_POLICY='{
  "HeaderTimeoutMS": 30000,
  "Clients": [{"Key":"client-a","Quota":100,"RPS":2,"Burst":4}],
  "Targets": [
    {"URL":"http://127.0.0.1:9001","Key":"a","Model":"demo","Weight":2,"InputPerMillion":1,"OutputPerMillion":3},
    {"URL":"http://127.0.0.1:9002","Key":"b","Model":"demo","Weight":1},
    {"URL":"http://127.0.0.1:9003","Key":"c","Priority":1,"Scene":"dev"}
  ]
}'
go run ./cmd/seikogw
```

在另一个终端发请求。若两个主渠道都不可用，dev 请求才会进入第三个渠道。

```sh
curl http://127.0.0.1:8080/v1/messages -H 'x-api-key: client-a' -H 'X-Seiko-Scene: dev' \
  -H 'Content-Type: application/json' -d '{"model":"demo","max_tokens":64,"messages":[{"role":"user","content":"你好"}]}'
curl -H 'Authorization: Bearer local-admin' http://127.0.0.1:8080/metrics
curl -H 'Authorization: Bearer local-admin' http://127.0.0.1:8080/dashboard -o /tmp/seikogw-dashboard.html
```

## 不用真实密钥的验收

[故障注入测试](internal/server/gateway_test.go) 会启动临时 HTTP 服务。运行第一条命令时，观察日志里 attempts 为 2 的请求，表示首选渠道失败、备用渠道接手。Python 脚本会启动独立网关和模拟上游，验证官方 SDK 能还原流式工具参数。

```sh
go test -v -count=1 ./internal/server -run TestRetryAndQuota
go test -race ./...
go build -o /tmp/seikogw-check ./cmd/seikogw
python3 -m venv /tmp/seikogw-sdk
/tmp/seikogw-sdk/bin/pip install anthropic==0.125.0
/tmp/seikogw-sdk/bin/python scripts/check_messages.py /tmp/seikogw-check
```
