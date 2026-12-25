# SeikoGW 接入与扩展设计

## 接入新协议与分析维度

- 在 internal/server 中按协议识别终止和生成原因，用拆包与原字节透传测试覆盖。未知原因保留为未知，避免记录自由文本。归类与复查统一由 internal/insight 负责。
- 客户端只在可信入口关联配置版本和明确指定的参数。自然流量按已观察条件分组，缺失值不从今天的目录补写。扩充 metering.ObservedConfig 时检查分组标识兼容、首页跳转及已保存组合。没有可信身份的入口继续支持未归属筛选。
- 新增统计先确定分母、样本范围、取消与纯中转处理，再实现纯 Go 累加器。用 store 的临时数据库核对汇总、下钻、并发写入和旧数据。前端复用 Explore、UsageCharts 和 Dialog。样本只按需打开，切页停止轮询。
- 协议回归可通过 benchmarks/stream-stop 的固定历史快照和已审阅补丁重跑。评测证据和设备模拟数据不得计入真实使用量。

### 扩展请求观测

接入新的客户端用途时，先在已绑定的入口确认元数据来源，再把已知值映射到固定类别。同步检查 store 的 usageKind、前端 purposeName 与证据说明、分组键和后续复核条件。用冲突、无标记、超长值及纯中转请求验证降级。不得将原始客户端标签或正文写入目的分类。

新增环境检查项时，在 doctor.CompareEnvironment 声明字段、缺失语义与可比较条件，单独审查前端 environmentExport 的导出白名单。统计某个变化的发生率时不要先按该变化的结果过滤样本。

## 独立工具的边界

目前在同一个 Go 模块内维护[五个独立命令](../README.md#独立工具开发版)。`cmd/` 负责参数、文件、输出和退出码。核心逻辑留在 `internal/`，使用内存中的 HTTP 接口或可读数据流，测试无需桌面界面或真实账号。

| 命令 | 核心入口 | 与 SeikoGW 共享的部分 |
| --- | --- | --- |
| seiko-doctor | [doctor.Run](../internal/doctor/doctor.go) | 命令注入内置网关工厂，检查逻辑只依赖标准库的 HTTP 接口 |
| seiko-trace | [trace.Inspect](../internal/trace/report.go) | 网关记录路径，桌面端[按字段导出](../frontend/wireExport.ts)，命令只读导出文件或标准输入 |
| seiko-bench | [bench.Compare](../internal/bench/compare.go) 与 [local.Record](../internal/bench/local/experiment.go) | 保留只读报告比较，独立执行层只为编译时收录的[工程题](../benchmarks/README.md)准备快照和运行验收 |
| seiko-guard | [guard.Compare](../internal/guard/guard.go) | 与用量分析共用 [requestshape.Measure](../internal/requestshape/shape.go) 的字段分类 |
| seiko-cost | [cost.Reconcile](../internal/cost/day.go) | 复用 [deviceusage](../internal/deviceusage) 的每日摘要格式，无需连接其他设备 |

独立分发可以先从二进制开始。若其他仓库开始复用，或某个工具需要独立发布节奏，优先评估依赖最少的 SeikoBench。拆分前固定输入样例、JSON 输出、错误语义与退出码，确认许可和第三方声明，再用两边的测试验证兼容性。Go 的 `internal/` 有导入范围限制，独立仓库应迁移核心包或定义公开接口，避免复制网关实现。

## 目标与边界

客户端负责决定请求如何进入网关，上游负责决定请求发往哪里、使用谁的凭证。两者通过协议连接。账号、模型、费用来源是三件独立的事。同名模型可能来自不同账号或不同计费渠道，不能凭模型名替用户切换。

```text
本机工具 ── 地址、临时密钥、模型 ──┐
CLI 启动器 / 桌面配置 ────────────┴→ 回环监听 → 鉴权、路由、协议检查
                                                  ↓
本机工具 ← 流式事件 ← 用量与终态记录 ← 静态密钥出口 / 订阅驱动
```

| 入口 | 普通网关 | ChatGPT 订阅网关 |
| --- | --- | --- |
| 本机 Responses HTTP 客户端 | 依上游和转换策略 | 流式、完整历史、受限工具集 |
| Codex CLI、桌面配置 | 启动器或配置接入 | 提供实验入口，需验证具体版本工具集 |
| Chat Completions、Messages | 依上游和现有协议适配 | 暂不提供 |
| 仅远程服务发请求的工具 | 无法直连本机回环 | 同左 |
| Codex 原生订阅启动 | 绕过本地网关 | 保留为独立入口 |

## 实现与接口

1. **账号授权**。internal/plan/auth.go 的 Login 先启动随机回环端口，用系统浏览器执行 PKCE，验证 state、签名、签发方、受众、nonce 和账号主体。初次注册保存签发的客户端 ID，再授权复用同一注册。store.go 将主机标识、各账号凭证写入用户配置目录 SeikoGW/plans.json。文件为 0600 明文，不读取 Codex 凭证，不进入钥匙串。当前仅在进程内串行刷新，避免同时运行多个实例。撤销失败保留记录供重试。
2. **选择线路**。frontend/PlanGateway.tsx 调用 PlanAccounts 和 PlanModels，页面只拿展示信息。cmd/seikogw/plan.go 的 StartPlan 再查模型目录，锁定一个授权和一个可见模型，生成独立单目标策略。Desktop.serve 复用原有监听、临时密钥和统计。网关运行时先停止再切换。修改普通 API 密钥不会热替换订阅池。
3. **客户端能力**。cmd/seikogw/capabilities.go 维护启动器标识、名称和所需协议。State 下发清单和当前入口，Clients.tsx 按协议过滤，connect 再检查。普通线路列出网关能接收的协议，具体模型和工具仍可能拒绝。手动配置与需要还原文件的桌面接入保留各自界面。
4. **出站**。internal/config 的 RequestDriver.Build 接收上下文、路径、请求体与流式标记。internal/server/outbound.go 只在运行时注入驱动，不从 JSON 加载可执行行为。普通线路保留原有静态密钥逻辑。internal/plan/driver.go 限定官方 API 目标，重新构造鉴权头，强制关闭存储，要求完整输入，拒绝不支持的工具和续接方式。订阅不加入付费降级池。
5. **观测**。订阅路由暂用内部编号 -2，统计按来源聚合，未按授权拆账。流开启后 HTTP 状态无法改写，调用方必须检查终态。缺少 response.completed 的流按异常记账。网关 Token 统计、Codex 登录账号的额度快照、实际订阅账单各自独立。

## 如何新增工具

| 需求 | 最小改动 | 验收 |
| --- | --- | --- |
| 自带自定义地址和密钥，协议已支持 | 直接使用本地网关页的 /v1 地址、临时密钥和模型 | 流完成，历史显示正确来源，停机后连接失效 |
| 自动启动新 CLI | 注册 LauncherSpec，在 clients.go 实现该工具的参数或隔离环境 | 检查路径引号、无效模型、断开与临时文件清理 |
| 自动修改 IDE | 单独实现读取、预览、应用、检查、还原 | 只改托管字段，保留用户并发修改，重启需可选择 |
| 新请求协议 | 在协议层实现请求与响应事件的双向映射 | 文本、工具参数分片、调用 ID、取消、错误、用量均需回放测试 |
| 新授权方式或厂商 | 实现独立账号存储和目录查询，注入 RequestDriver | 禁止凭证串线，验证刷新、撤销、重定向和故障隔离 |

## 后续交付顺序

- **先验证真实授权**。使用独立测试账号授权，选可见模型，仅发一次无工具的短文本流。核对请求来源、完成事件、重启后的续期与撤销。再分别验证 Codex CLI 和桌面端的工具声明，遇到不支持的工具明确报错。测试前告知会用订阅额度。
- **补全协议能力**。将入口列表细化为流式、工具类型、历史方式和模型能力的交集。先做 Chat → Responses 文本与流式事件，再做工具调用与 Messages。保持原有 Responses → Chat 转换方向独立，禁止静默丢弃工具。
- **扩展配置自动化**。第二个可自动写入的 IDE 出现时提取统一配置生命周期。共享差异预览、版本检查、备份与回滚，每种工具只处理自己的文件格式。远端无法访问回环的产品只提供兼容提示。
- **多账号与路由**。引入稳定的来源和脱敏授权引用，替换特殊编号，补跨进程凭证锁与按授权统计。只有明确选择后才允许跨账号或计费渠道切换。流式输出开始后禁止自动重放。

参考 [授权注册](https://developers.openai.com/siwc/token-sharing-open-source/sign-in)、[会话续期](https://developers.openai.com/siwc/token-sharing-open-source/profiles-and-sessions)、[模型与推理](https://developers.openai.com/siwc/token-sharing-open-source/models-and-inference)、[预览限制](https://developers.openai.com/siwc/token-sharing-open-source/preview-limitations)。

## 添加新的客户端或上游

- 客户端适配器消费统一目录，按协议过滤，保存授权范围并核对写入后的配置。参考 `SetBuddy` 和 `SetCodexList`。客户端归属由 `NewTrackedFor` 绑定，不能从请求头推断。
- 上游适配器负责鉴权、模型发现和请求构造。可选实现 `ObserveResponse` 和 `QuotaUntil` 提供额度信息。调度时只读内存，避免在池锁中访问网络或磁盘。
- 路由模板由 `internal/routegroup` 编译成优先级与权重。新增模板需要同步验证计费授权、缺失账号、模型能力和备份兼容性。

## 新增实验执行器

实现 [Runner.Generate](../internal/bench/experiment/runner.go)，遵守取消、超时、临时环境、完整输出与有限诊断约定。在计划校验中显式登记受支持的模式和版本，在 CLI 装配适配器。扩展需要同步设计授权来源、配置摘要、请求证据及报告的准入规则。当前仅接受本机固定样例，未知补丁进入待审状态，不能靠执行器自行授权。新增真实供应商前还需解决执行隔离、计费授权与用量核对。

## 桌面适配边界

- 新增题目时更新嵌入清单、固定快照、验收材料、样例选择与桌面题目说明。用 `TestBenchExamples` 对照真实执行，特别检查顺序变化。未知补丁继续停在待审阅状态。
- 新执行器从 Go 的计划校验和 `Runner` 适配开始，明确允许的运行环境、取消和证据来源。桌面仅开放通过验收的模式。导入报告不得成为可执行计划或授权。
- 可复用逐轮进度回调和报告对象，无需引入 Wails。未来统一记录页可按实验 ID 打开同一份历史。新增来源应明确标识计量和信任边界，不能把本机演示汇入日常用量。

## 扩展日常活动

新增客户端先明确可核实的授权范围，再补入口显示名称和并发归属测试。不要从 User-Agent 或自报头补认历史身份。新增证据字段需要兼容旧事件缺失值，先验证在网关与存储中保留的最小字段，再在详情按需显示。保持脱敏导出的显式字段清单。

新增诊断规则时为 [activityIssues](../frontend/activityIssues.ts) 添加命中、误报和缺失证据测试。复核需要指定哪些观察条件必须相同。计价调整在 metering 统一处理，使用 Store.Activity 与 Usage 的同源样本核对。

扩展流式协议时，先确认能在现有分帧位置读到哪个协议的结束事件。补齐正常、缺失、冲突、取消及透传字节不变的用例。没有协议依据时保留未确认。接入其他客户端时，只有能独立绑定配置授权的入口才能声明版本匹配。新增核对条件请同步检查 insight.Event.CanCompare、CompareLater 与 Store.FollowUp，覆盖换账号、路径变化和缺字段。
