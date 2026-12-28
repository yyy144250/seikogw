# SeikoGW

[简体中文](README.md) · [Download for macOS](https://github.com/yyy144250/seikogw/releases) · [Build from source](#build-from-source)

Run Codex CLI and Claude Code through a local model gateway. Choose models per task, limit the number of requests, and see which tasks use the most tokens. The desktop UI is in Chinese. The previews use sample data.

In the macOS development build, open **设置 → Agent 数据** to let Codex or Claude Code read [local MCP reports](docs/MCP.md) on usage, sessions and failures. Sharing is off by default. The grant covers local clients running as the same OS user. Amounts require a separate opt-in. Clients may send reports to a model.

## Measure cost per successful Agent run

In the development build, press **⌘K** and search for **AI 应用**. The local collector accepts completed runs from instrumented Node.js applications, even when model traffic bypasses the gateway. Inspect tool failures, retries and [step timelines](docs/screenshots/agent-trace-detail.png). Missing usage or pricing leaves cost per success unknown.

Run `bash scripts/trace-agent.sh` from the repository root with Node.js 22+, npm and Go. It installs the packed [TypeScript SDK](packages/trace-sdk), runs a separate review Agent against a loopback model fixture and checks four business outcomes. Dependency installation requires npm access or a warm cache. No model account is needed. See the [integration guide](docs/APP_TRACE.md).

## Trace a request from the workspace

In the development build, open **项目分析 → 项目周报** for a [weekly report](docs/screenshots/project-weekly.png). Compare two completed Monday–Sunday weeks, review older weeks, or switch to the last seven full days. Follow findings to the original calls. Preview a Markdown summary with project aliases and optional questions for an agent. Amounts are off by default. Nothing is sent automatically.

Open **项目分析 → 健康分析** in the development build to compare two seven-day periods ending yesterday, two 30-day periods or two rolling 24-hour windows. Select a project to separate request volume from average usage per request, inspect a failed call or follow a context signal to a session. Token differences require complete metering. [Example with synthetic data](docs/screenshots/project-health.png) · [Coverage and limits](docs/ACTIVITY.md#项目健康分析)

In the development build, open **概览 → 成本优化与日报** for suggestions based on today's five highest-token sessions. Open **查看完整会话 → 上下文优化助手** and inspect repeated tool results, abrupt increases or a recurring large component. Select a category and click **开始跟踪** before trying one change in the same chat. Use **概览 → 看变化** to compare up to three qualifying calls on each side. Changes in workload can also affect the numbers.

The [context coach](docs/screenshots/context-coach.png) prepares a local instruction for Codex. Preview or copy it into the original conversation. You can also ask that conversation to prepare a handoff for a new chat. The coach sends nothing automatically. Each chat has its own baseline.

Open **会话 → 上下文分析 → 增长时间线** to find the largest measured increase between consecutive requests. Select a bar to compare the two payloads and trace later copies of a tool result. The [sample](docs/screenshots/context-growth.png) highlights request 8. Request 13 is larger, but request 12 lacks a measurement, so its change is unknown. The separate token chart uses upstream counts.

Open **会话 → 上下文分析** in a session to inspect the measured JSON bytes for instructions, tool definitions, messages, tool results and other fields. Switch between cumulative, peak and latest measured sizes. Open **核对明细** to trace repeated tool results to their first and latest requests. Use **上下文变化** to compare per-request averages after an adjustment. Payload size alone cannot establish waste, cache use or monetary savings.

These development previews use isolated sample data. The dashboard starts with four recent calls and expands to eight. Choose **趋势与排行** for hourly details. Open an issue to check whether the protocol ended and why generation stopped. Press **⌘K** to jump directly to **请求记录** (request history) or **项目周报** (weekly report). After a fix, inspect a later call without replaying traffic.

![Daily workspace](docs/screenshots/dashboard.png)
![Request diagnostics](docs/screenshots/diagnosis.png)

Launch Codex CLI with a project or link a task to a repository. Inspect usage by project, compare priced traffic across periods and check configuration differences against actual samples. Traffic mix and missing measurements limit comparisons. Use controlled engineering tests for patch verification.

![Project analysis](docs/screenshots/projects.png)
![Observed configurations](docs/screenshots/compare.png)

Device sharing separates grants issued on this computer from authorized models on another computer. Local network sharing is opt-in. The screenshot uses simulated devices.

![Shared devices](docs/screenshots/devices.png)

## Give each task its own budget

The first task hits its 18-request limit. Adding five requests lets it continue while the second task stays at 8 of 15.

![Extending one task's request allowance](docs/screenshots/budget.gif)

## Get started

1. On an Apple silicon Mac, download the arm64 DMG from Releases and drag SeikoGW into Applications. The beta is locally signed and has not been notarized by Apple. macOS may block it.
2. Already signed into ChatGPT in Codex? Use [first-run setup](docs/screenshots/first-run.png) and choose **选择客户端 → Codex 桌面端 → 预览接入**. If you see multiple connection modes, select **Codex 登录** before previewing. Review the changes, confirm and restart Codex. After a normal call, use **刷新记录** in Overview. For a separate API, add an endpoint and credentials under **供应商** (Providers). Check **模型库** (Models) for the synced catalog. Optional daily reference updates download public metadata from models.dev.
3. For an optional CLI task, open **任务中心** (Tasks), select a locally installed CLI and model, and create a task. Launch through its dedicated command to associate requests with that task.
4. In **用量分析** (Usage), inspect request latency, cache reads and estimated costs. A missing price does not imply free usage.

![Usage by hour and model](docs/screenshots/usage.png)

The gateway listens on loopback by default. Manually saved API keys and subscription credentials are stored in plaintext under your user directory. Keep configuration and backup files private. Account migration requires fresh credentials on the receiving Mac.

## Share with another Mac

Under **设备共享** (Devices), try a simulation invitation on a trusted private network. It returns a fixed response without using a paid model. A usage invitation shares aggregate counts. A model invitation routes prompts through the sharing Mac to its provider and may incur charges on its account. Local tools still run on the requesting Mac.

## Build from source

Use Go 1.26 or newer, Node.js 22.22.x, npm, and Xcode Command Line Tools on macOS.

```sh
make desktop-open
```

See the [architecture](docs/ARCHITECTURE.md) and [roadmap](docs/ROADMAP.md) for design notes and verification status in Chinese.
