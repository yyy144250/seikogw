# 推理档位对照实验 v1

从可信、包含历史提交的仓库根目录运行，准备[离线验收依赖](../README.md)。本地生成与验收均会执行程序。只使用受信任的 Git、Go 和可选的 Codex CLI。

```sh
go build -o bin/seiko-bench ./cmd/seiko-bench
reports=$(mktemp -d)
bin/seiko-bench experiment plan benchmarks/experiments/effort.json
bin/seiko-bench experiment run -json benchmarks/experiments/effort.json > "$reports/effort.json"
bin/seiko-bench experiment report "$reports/effort.json"
```

直接用 `experiment run benchmarks/experiments/effort.json` 可在终端查看结果。plan 预览和 run 各自分配新 ID。report 只读本地 JSON，重新计算汇总，支持 `-json`。所有输入文件上限为 2 MiB。网关诊断日志与报告分流，重定向时保留标准错误独立。

## 读懂结果

- 两个工程任务分别执行 Medium 与 High，各三次。每个任务和重复编号组成一对，差异方向始终为 Medium → High。首轮是该任务、该档位重复编号 1 的状态。每轮只有一次生成机会。
- `loopback` 使用模拟客户端，经本机临时网关接收固定修复。期望 12 轮通过、6 对可比。每轮分别检查 10 或 14 项断言。同一任务两档位收到相同补丁，期望无断言变化。推理参数题内置的各种档位是测试输入，与请求生成补丁的档位分别记录。
- `mock` 可将 effort.json 的 mode 改为此值进行纯本地验收。没有网关请求，无法核实生成档位。没有推理排名、真实 Token 或价格。
- `synthetic` 刻意交替返回部分修复和完整修复。502 题预期先增加 9 项通过，再回退 9 项。推理题分别为 10 项。此模式只检验报告方向。
- `codex-loopback` 通过真实 CLI 走本机流式入口，模拟端返回固定补丁。仅核对 CLI、参数和补丁传递，不评价模型自主编程能力。接收端收到指定值，仍无法确认模型内部计算量。

```sh
bin/seiko-bench experiment run benchmarks/experiments/synthetic.json || test "$?" -eq 1
bin/seiko-bench experiment run -allow-codex benchmarks/experiments/codex.json
SEIKOGW_TEST_CODEX=1 GOPROXY=off go test -count=1 -run '^TestCodexLoopback$' ./internal/benchbridge
```

启动真实 CLI 需要显式开关，版本与 codex.json 中 agentVersion 精确匹配。更换 CLI 前先审核版本、沙箱和配置兼容性。两道题各配对一次，可把 repeats 设为 3。使用临时 HOME、CODEX_HOME、临时凭证、只读模式和本机回环服务，关闭更新与分析，未使用个人订阅。只读模式和临时目录不提供系统级网络或文件隔离。

## 配置和证据

使用 [effort.json](effort.json) 的严格字段集。version 固定为 1。agent 与 agentVersion 按模式校验。model 只用于本地模拟。route 固定为 local-fixture。tasks 是不重复的内置题目，efforts 固定为 medium、high。order 可用 fixed 或 alternate（每对交换调度顺序，并发时不保证完成顺序）。repeats 为 1–20，最多 100 轮，parallel 为 1–4。timeoutSeconds 为 1–600，覆盖准备、生成与验收，题目自己的验收时限仍有效。requestLimit 为每轮受理的客户端请求数 1–100，协议回退另记上游尝试，不重复扣请求次数。

报告 version 为 1。experiment.plan 记录条件与计划，results 逐一对应 trials。generation 只保留补丁摘要、耗时、错误码和可选追踪。evaluation 为原单次验收记录。生成计时包括客户端和模拟服务开销，验收计时包含本机构建与运行，外层 elapsedNs 是整体墙钟耗时，均以纳秒计。缺失测量不能当作零。summary 记录轮次数、首轮状态和成对断言差异。Failed 仅统计可核对的行为失败。构建、环境、基础设施、超时、取消和未核实分列。请求路径缺失或不一致时，仍单独展示工程行为对照。

每轮按顺序核对 Requests 中的入口模型、Wire.Inbound、Attempts 和接收端 Received。缺少用量时 Usage 为 null，ReportedTokens 仅累计已知模拟值，MissingUsage 单列。CostUSD 为 null。各摘要只用于本地一致性校验，不提供来源认证。新语义应增加版本，旧单次报告和 JSONL 比较继续使用原命令。

退出码 0 表示所需检查通过，1 表示存在失败轮次，2 表示输入错误、证据不足、取消、超时或未完成。纯 mock 不要求链路证据。仅与对应任务的已审阅内置样例逐字节一致的补丁自动送验。未知补丁只记录待审状态与摘要，清理时丢弃内容，当前无法在报告中恢复或批准它。

## Mac 上的操作顺序

1. 打开「项目 → 工程评测」。内置示例展示两份已知补丁的预期差异，随客户端提供。浏览和导入均不需要 Git 或账号。
2. 进入「任务库」展开可编辑文件、受保护文件、提交和检查项目。点「新建实验」默认选择两题，题目行内的按钮只选该题。
3. 选择可信的 SeikoGW Git 仓库根目录。需要完整历史、本地 Go 1.26 或更高版本、历史依赖缓存和回环连接。若从 Finder 找不到工具，请确认工具安装位置，或从已配置 PATH 的终端直接启动包内可执行文件。客户端不自动获取依赖。
4. 用「本机回环模拟」预览。两题 × 两档 × 三次为 12 轮，每轮最多 3 次客户端请求，合计上限 36 次。点「检查环境并开始」。固定补丁模式省去网关请求，合成差异模式交替提供不同补丁以检查报告。真实 CLI 模式要求 codex-cli 0.180.0-alpha.5.1 并单独确认，使用临时 HOME 和模拟凭证。所有模式只验收内置补丁，临时目录无法隔离恶意代码。
5. 可以切换页面，或取消以保留已完成部分。进入「实验记录」选择任务和轮次，A 为 Medium，B 为 High。展开请求证据，查看模拟入口与接收端。相同补丁通过只表明测试场景下行为一致。
6. 完成后可导出 JSON，再从列表导入。桌面导入上限 4 MiB，CLI 文件上限 2 MiB。只读导入仅在该页保留，补丁正文由内置样例按摘要匹配。导出只包含结构化证据。本机记录在 `~/Library/Application Support/SeikoGW/bench/v1/`。意外退出后中断的实验不会自动恢复执行。

### 兼容性与解释

报告外层仍为 v1。新实验带有 `experiment.identity=1`、开始时间、生成编号和验收编号。旧数据缺失的编号或开始时间保持未知，可查看工程检查。严格的生成配对需要独立身份及一致的请求路径，因此旧报告可能得到 CLI 退出码 2。原始 JSONL 与单次验收命令仍可使用。实验记录没有签名，不能用于认证提交者。

`Pairs.Engineering` 是行为对照，`GenerationGaps` 描述未核实的生成条件，`Metering` 表示模拟上报覆盖。成本无真实计价，耗时受本机负载与缓存影响。跨轮工具链变化会在 Warnings 中提示。同一轮多次验收不能增加独立生成数。
