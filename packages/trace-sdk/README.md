# @seiko/trace

Node.js 22+ 的本地 ESM 包。没有运行时依赖。进入本目录执行 `npm ci`、`npm test`、`npm pack`，再在应用目录执行 `npm install /绝对路径/seiko-trace-0.1.0.tgz`。

## 使用

用 `seiko-trace init -app review-agent -env demo` 签发专用令牌，通过环境变量 `SEIKO_TRACE_TOKEN` 交给应用。启动 `seiko-trace serve` 或桌面端采集器。`SEIKO_TRACE_ENDPOINT` 默认为 `http://127.0.0.1:4319`，仅支持 HTTP 回环地址 `127.0.0.1` 或 `[::1]`，不含路径。初始化时会校验配置。

```js
import { createTracer } from "@seiko/trace";

const tracer = createTracer({ app: "review-agent", environment: "demo" });
try {
  await tracer.trace("review", async run => {
    const diff = await tracer.tool("read_diff", () => readDiff());
    const verdict = await tracer.span("decide", () => review(diff));
    run.setStatus(verdict.valid ? "ok" : "error");
    return verdict;
  });
} finally {
  console.log(await tracer.flush());
}
```

业务代码提供 `readDiff` 和 `review`。每个回调可同步或异步返回。最外层 `trace` 的结果由应用显式标记，未标记为 `unknown`。步骤正常返回默认为 `ok`。未捕获的异常原样抛出并记为 `error`，中止异常记为 `canceled`。请在根回调内等待所有子任务并消费完响应流。

## 模型调用

- 在已有 OpenAI 客户端构造参数中传入 `fetch: tracer.openaiFetch()`。默认提供商为 `openai`。其他兼容服务使用 `tracer.openaiFetch(globalThis.fetch, "local")`，按对应提供商和请求模型配置单价。
- 自动采集 POST Chat Completions 和 Responses 的 JSON 请求，每次重试各记一次。相同的有效 `X-Seiko-Request-ID` 在单次运行内仅计首次。支持 JSON 响应及以空行分隔事件的 SSE。Chat 流式调用需应用自行设置 `stream_options: { include_usage: true }` 才能收到用量。缺失用量保留为未知。请求 JSON、响应 JSON、流式事件的解析上限各为 1,048,576 个 UTF-16 代码单元。超限后停止解析该响应，仍传递原始数据。仅 Chat 用 `[DONE]` 确认流结束。Responses 依据完成、失败或未完成事件判断。
- 其他客户端可手动记录。对同一次调用只选一种采集方式，以免重复计费。

```js
await tracer.model("classify", { provider: "local", model: "demo-mini" }, async span => {
  const result = await classify();
  span.setUsage({ input: result.inputTokens, output: result.outputTokens });
  return result;
});
```

## 数据边界

名称只使用固定标签。不要填入密钥、路径、用户输入或业务标识。自动采集在进程内临时解析请求和响应，发送字段限于应用、环境、名称、ID、层级、耗时、时间、状态、提供商、模型、用量和丢弃数量。采集器负责计价。

每次运行最多 256 个步骤。越限、无效标签或重复请求导致跳过的步骤计入该次运行的 `dropped`。每次提交限 256 KiB 和 24 小时运行时长。每个 tracer 最多同时发送 16 次，超时 1.5 秒，无重试、重定向或持久队列。等待所有运行后调用 `flush()`，返回该实例累计的成功发送数 `sent`、发送失败数 `failed` 和发送前整次丢弃数 `dropped`。发送失败不会改变业务结果。
