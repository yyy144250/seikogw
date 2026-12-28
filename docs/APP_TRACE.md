# 分析 Agent 应用的用量与成本

按 **⌘K** 搜「AI 应用」，或在 **用量分析** 的来源菜单选择 **AI 应用**。这个视图回答三个问题。

- 业务完成了几次？由应用给出结果，工具失败也能看见。
- 一次成功平均用了多少模型费用？把失败尝试消耗的钱也算进去。
- 哪一步最贵？从 **费用归属** 找到调用位置，再从 **运行记录** 展开时间线。

开发版支持本机 Node.js 应用主动上报。可以沿用已有模型服务地址，无需更换模型或启动 SeikoGW 网关。采集默认关闭。下面的演示使用真实的独立 TypeScript 程序和本机模拟模型，金额使用示例单价。

![独立 Agent 的四次代码审查，含一次失败与两次未计价的模型请求](screenshots/agent-traces.png)

## 先看演示

在仓库根目录运行。需要 Node.js 22+、npm 和符合 [go.mod](../go.mod) 的 Go。首次安装依赖需要网络或已准备好的缓存。

```sh
bash scripts/trace-agent.sh
```

[脚本](../scripts/trace-agent.sh) 在临时目录打包 SDK，以压缩包安装到[另一个应用](../examples/review-agent/src/main.ts)，开启临时采集器，执行四次并发代码审查，核验结果，输出报告后清理。默认不会写入桌面库。加 `--keep` 可保留独立演示库，按输出提示设置 `SEIKO_TRACE_DB` 后用命令行查询。

| 操作筛选 | 实际执行情况 | 读报告时注意 |
| --- | --- | --- |
| 全部 | 4 次运行，3 次成功，8 次模型请求 | 只有 6 次有用量，已计部分为 0.002 美元，完整的每次成功费用未知 |
| review | 两次运行中一次工具找不到变更，另一次交付了审查意见 | 成功的运行花 0.00073 美元，失败花 0.00027 美元。合计除以一次成功，得到 0.001 美元 |
| review-incomplete | 一次遇到 429 后重试，另一次最终回复没有用量 | 两次业务均成功，5 次模型调用只有 3 次可计价 |

**在桌面看同一组数据**。打开「AI 应用」，点 **开启采集 → 接入与单价 → 示例应用**。首次注册按向导先把命令放进终端，点注册将令牌复制到剪贴板，保存演示单价后再运行命令。已有令牌时在当前终端设置 `SEIKO_TRACE_TOKEN`，运行 `bash scripts/trace-agent.sh --send` 即可。关闭向导并点 **刷新**。每运行一次会新增四条记录。关闭采集仍可以查历史。

展开成功的 `review`，依次检查规划请求、`read_diff`、汇总请求和最终判定。再打开失败的 `review`，可见读取变更失败，只有第一次模型调用。时间条共用起点，父步骤和子步骤可能重叠，不能把时长相加当作总耗时。

![展开代码审查运行，查看步骤层级、模型调用、用量及接收时单价](screenshots/agent-trace-detail.png)

## 接入自己的应用

### 1. 选择一个采集器

桌面用户点 **开启采集 → 接入与单价 → 自己的应用**，填写应用和环境，先注册再保存单价。按提示将复制的令牌用于应用进程的 `SEIKO_TRACE_TOKEN`。粘贴板和历史记录可能被其他工具读取，使用后清空，不要把令牌写进仓库。丢失时需更换，旧令牌会失效。

也可单独运行 CLI。以下命令在仓库根目录执行，首次注册把令牌写入当前终端变量。使用同一台机器上的另一个终端启动采集器。默认端口与桌面采集器相同，二选一即可。

```sh
# 终端 A，登记一次。下面的单价仅作演示
go build -o bin/seiko-trace ./cmd/seiko-trace
SEIKO_TRACE_TOKEN="$(bin/seiko-trace init -app my-agent -env dev)"
export SEIKO_TRACE_TOKEN
bin/seiko-trace price -app my-agent -env dev -provider local -model demo-mini -input 2 -cached 1 -output 4

# 终端 B，在相同的仓库根目录执行。用 Ctrl+C 停止
bin/seiko-trace serve
```

凭证按应用与环境绑定。重复注册会被拒绝，只有需要轮换时才加 `-rotate`。自选端口可用 `serve -addr 127.0.0.1:4320`，并在应用进程设置 `SEIKO_TRACE_ENDPOINT=http://127.0.0.1:4320`。不要把采集地址填到模型服务的 Base URL。

### 2. 安装 SDK 并检查送达

继续在终端 A 操作。SDK 是本地 ESM 包，尚未发布到 npm。安装包内只有编译后的代码、声明与说明等元数据，无运行时依赖。

```sh
(cd packages/trace-sdk && npm ci && npm pack)
sdk="$PWD/packages/trace-sdk/seiko-trace-0.1.0.tgz"
# 切换到自己的应用目录，也可新建临时空应用
cd "$(mktemp -d)"
npm install "$sdk"
```

将下面的代码保存为应用目录的 `check.mjs`，执行 `node check.mjs`。它只使用固定的模拟计数验证上报，不发模型请求。

```js
import { createTracer } from "@seiko/trace";

const tracer = createTracer({ app: "my-agent", environment: "dev" });
try {
  await tracer.trace("check", async run => {
    const ok = await tracer.tool("read_diff", () => true);
    await tracer.span("plan", () =>
      tracer.model("demo", { provider: "local", model: "demo-mini" }, span => {
        span.setUsage({ input: 100, cached: 10, output: 20 });
      })
    );
    run.setStatus(ok ? "ok" : "error");
  });
} finally {
  console.log(await tracer.flush());
}
```

预期 `sent: 1`，回到桌面刷新，选择 `my-agent / dev`。使用上面的单价时，费用为 0.00027 美元。写入凭证仅能提交数据。查看报告需能访问本机记录库。

### 3. 替换为应用里的真实步骤

用 `tracer.trace` 包住一次有业务意义的操作，例如处理一张工单。在回调内等待所有子任务和流式读取完成。用 `span` 包住阶段，`tool` 包住工具，按应用的实际交付条件标记 `run.setStatus("ok")` 或 `"error"`。未标记的正常返回为 `unknown`，抛出异常会保留原异常，记录失败或取消。

- 已经使用 OpenAI 客户端时，在构造参数中传入 `fetch: tracer.openaiFetch()`。适配 POST Chat Completions 和 Responses，读取 JSON 或 SSE，每次客户端重试单独记录。Chat 流式请求需由应用自行请求返回用量。默认提供商为 `openai`，兼容服务可传 `tracer.openaiFetch(globalThis.fetch, "custom")`。
- 其他客户端用上面的 `tracer.model` 包住调用，按返回的真实用量设置 `setUsage`。缺失的计数不要填零。对同一请求只选择自动或手动记录其中一种。
- 按上报的提供商和**请求模型名**精确设置单价。经网关时有可能发生路由或协议转换。若响应带有效的 `X-Seiko-Request-ID`，可从时间线点 **核对本机请求**。只有本机保留了相应记录时才能核对。不要将网关金额和应用金额相加。
- 详情见 [SDK 示例与限制](../packages/trace-sdk/README.md)。接入实际模型仍按原服务规则产生用量。

## 查询和计价口径

在仓库根目录运行。最后一步在终端输入第一条命令列出的一个 Trace ID。

```sh
bin/seiko-trace report -app my-agent -env dev -days 7
bin/seiko-trace report -app my-agent -env dev -name check -json
read -r trace_id
bin/seiko-trace show -app my-agent -env dev -trace "$trace_id" -json
```

- 按运行开始时间选近 1、7 或 30 天，按操作名或状态筛选。每页 20 条，继续翻页要沿用返回的 `-snapshot`、`-to` 并增加 `-offset`。分组和操作名各最多展示 256 项，`limited` 表示存在省略，汇总仍覆盖整个筛选范围。
- 成功率等于明确成功次数除以筛选内全部运行次数，含失败、取消和未知。平均耗时使用每次运行的整体时长。`费用归属` 把每次模型消耗只算给直接上级步骤，无上级时归给模型调用本身。
- 费用以美元估算。每次用量按「普通输入 × 输入单价 + 缓存读取 × 缓存价 + 输出 × 输出价」除以一百万。普通输入等于输入总量减缓存，推理量已含在输出里。多个兼容计数字段同时出现时取非负最大值，限制在父项总量以内。按接收时的配置固定单价，之后改价不回填。
- 只有至少一次成功、有模型调用、全部调用已计价、无未知业务结果且无已报告的遗漏步骤，才展示筛选范围内的每次成功费用。只筛成功时看不到失败成本。JSON 先检查 `metered` 和 `priced`，零覆盖时合计数字 0 没有已知用量或金额的含义。未知的 `perSuccessUsd` 字段会省略。
- 输入大于零且两种输入价不同时，缺缓存量无法计价。用量缺失、没有单价时也会保留空缺。应用只能估算已上报的模型调用，不含基础设施、外部工具、人工或未送达的整次运行。

## 协议、隐私和故障排查

[版本 1 契约](../pkg/apptrace/run.go) 在一次运行结束后提交一个 JSON 对象。服务只监听本机回环，接收 `POST /v1/runs`、`Content-Type: application/json` 和 `Authorization: Bearer <写入令牌>`。不接收浏览器 Origin、URL 查询参数、压缩体或任意附加字段。

| 字段 | 规则 |
| --- | --- |
| version、app、environment | 版本 1。应用、环境和提供商限 1～64 个 ASCII 字符，英文字母或数字开头，可含点、下划线、短横线 |
| traceId、name、status | 32 位小写十六进制非零编号。操作名使用固定标签，最多 96 字符。状态取 ok、error、unknown、canceled |
| startedAt、durationMs、dropped | Unix 毫秒，运行最多 24 小时。可选 dropped 表示已知丢失的步骤数 |
| spans | 必填数组，最多 256 项。每项含 16 位小写十六进制非零 id、name、kind、status、startMs、durationMs。时间相对本次运行，parentId 可选且不可成环 |
| 模型步骤 | kind 为 model 时需 provider、model，可选 requestId 和 usage。usage 包含 input、output，可选 cached、reasoning。其余步骤为 step 或 tool |

- 单次提交最多 256 KiB。201 表示新增，200 表示同一内容重发。同一应用与环境下，重复使用运行编号提交不同内容或复用已有网关请求编号会返回 409。401 检查令牌和应用环境，400 核对契约，413 检查大小，415 核对媒体类型，503 核对本机负载或数据库。
- `flush()` 返回实例累计送达、失败和整次丢弃数量。先等待业务运行结束再调用。每个实例同时最多发送 16 次，超时 1.5 秒，无持久重试队列。进程意外退出可能丢失记录。若 `failed` 上升，先确认监听地址与令牌。若 `dropped` 上升，检查并发、标签和大小。
- 默认文件为系统用户配置目录下的 `SeikoGW/traces.db`，可用 `SEIKO_TRACE_DB` 或 CLI 的 `-db` 指定。桌面与 CLI 需指向同一库。数据库只存令牌摘要，运行信息留在本机 SQLite，未做单独加密。授权令牌不提供远程读取、改价或管理能力。
- SDK 在进程内解析响应，默认不上报提示词、回答、工具参数、源码或异常原文。名称字段仍由应用填写，格式检查无法识别所有敏感内容。只用固定业务标签，勿填文件路径、用户标识、正文或令牌。
