# 架构

## 应用运行与费用归属

```mermaid
flowchart LR
  Agent[独立的 Agent 应用] -->|模型调用| Provider[客户端原有服务或网关]
  Agent -->|业务结果和步骤| SDK[TypeScript SDK]
  SDK -->|每次运行结束后 POST /v1/runs| Collector[本机采集器]
  Collector -->|校验并原子写入| DB[(traces.db)]
  DB --> Report[tracedb.Report / Run]
  Report --> CLI[seiko-trace]
  Report --> UI[用量分析 · AI 应用]
```

- [SDK](../packages/trace-sdk/src/index.ts) 用异步上下文维护父子关系。模型适配器在消费响应时读取用量，采集请求走单独的本机连接。应用显式报告业务结果。上报失败与业务异常分别处理。
- [采集器](../internal/tracehttp/collector.go) 由命令行或桌面进程托管。默认关闭，HTTP 只提供写入。应用与环境共同限定凭证、运行编号和定价。注册、换令牌、改价与查询通过本机进程访问数据库。
- [协议与计价](../pkg/apptrace/run.go) 仅依赖 Go 标准库。[存储](../internal/tracedb) 在同一事务核对凭证、去重、写入运行与步骤、固定接收时的单价。应用库和网关库独立。应用报告可以通过请求编号定位本机网关记录，两份费用不能相加。
- [报告](../internal/tracedb/report.go) 固定时间范围和入库序号上界，逐次处理匹配运行。列表翻页保留快照，点击刷新重新取样。总计覆盖筛选范围，费用按每次模型调用的直接父步骤归属，避免嵌套重复累计。查询耗时随匹配的步骤数增长。
- [桌面服务](../cmd/seikogw/app_trace.go) 与模型网关分别启停。退出应用时关闭监听，关闭窗口仍可后台运行。[工作区](../frontend/TraceUsage.tsx) 按需加载，查看历史不会打开采集端口。

详见[接入方法、口径和限制](APP_TRACE.md)。

## 桌面导航与操作保护

- [应用入口](../frontend/app.tsx) 保留概览，按需加载各工作区。页面分组与报告命令集中在 [navigation.ts](../frontend/navigation.ts)。普通导航沿用原筛选与滚动位置。报告命令先由 [startReport](../frontend/PageSection.tsx) 取消目标页的滚动还原，再由 [activateViews](../frontend/Explore.tsx) 同步视图选择。只在下次挂载时消费的状态仍走 selectView。
- [数据库升级](../internal/store/migrations.go) 在同进程内串行处理待升级的连接，开始事务后重读版本。已是当前版本的连接直接返回。多个进程同时首次打开仍受 SQLite 自身锁机制约束。
- [接入状态](../cmd/seikogw/desktop.go) 分开表示本机备份、活跃入口和最近一次调用。备份提示只检查文件类型。恢复授权仍需 [已有配置校验](../cmd/seikogw/codex_resume.go)。切换接入模式不能给旧请求重新归属。
- [请求面板](../frontend/ActivityPanel.tsx) 沿用 Activity 查询和入库上界。结果筛选重置页码，保留其余查询条件。结果标签与 HTTP 状态分别展示。纯中转计数单列，Token 和金额沿用出口计量。[问题列表](../frontend/incidentRows.ts) 只调整当前页的展示顺序和折叠，不重算组或恢复结论。
- [停止确认](../frontend/gatewayStop.ts) 展示当时可见的影响，状态不可读时给出提示。StopWithReport 完成入口清理后再汇报归档错误。[单次分析](../frontend/analysisGuard.ts) 将确认与取消绑定到同一次操作，取消失败可重试，最终结果返回前保留对话框。

## 项目周报

- [ProjectWeek](../internal/metering/project_week.go) 从本地日历计算完整周。偏移 0 表示上周，1 至 7 表示更早的完整周，−1 表示截至昨天的 7 天。返回项目健康查询已有的两期边界。
- [ProjectWeekly](../internal/store/project_week.go) 在项目健康查询的一次遍历中，同时按项目和本地星期累加。每个项目的 [WeeklySignals](../internal/metering/weekly_signal.go) 独立判定，按优先级、同类影响幅度、项目编号排序。原请求明细与周报共享入库序号上界。周报按需计算，不保存额外的历史快照。
- [桌面接口](../cmd/seikogw/project_week.go) 提供完整周报和概览摘要。[概览提醒](../frontend/WeeklyReminder.tsx) 进入页面、手动刷新、更新归属或跨周时读取。日常请求轮询不重复汇总整周。关闭提醒仅在本机记住日期。跨日与跨周刷新会避开已打开的对话框。
- [复制预览](../frontend/weeklyCopyText.ts) 使用数字校验和固定枚举生成文本，不插入后端自由文本、项目标签或请求标识。新增洞察类型时需单独定义导出语义，未识别类型默认略过。运行 `go test ./cmd/seikogw -run '^TestDesktopWeeklyJourney$' -count=1` 验证提醒、原请求和项目详情使用的证据。

## 项目健康分析

- [ProjectPeriods 和 ProjectPulse](../internal/metering/project_pulse.go) 计算相邻的半开时间区间和可比差额。完整日使用本地日历，滚动窗口使用实际时长。计量或价格覆盖不足时保留已知小计，不补零推算差额。
- [ProjectHealth](../internal/store/project_health.go) 取得请求入库序号上界，一次遍历两期本机出口记录。沿用任务、启动器和会话的项目归属，按项目编号分组。没有可靠编号的请求单列。[ProjectDrivers](../internal/store/project_drivers.go) 校验项目、时间和序号，按同一上界查询趋势、模型和用途。打开明细也沿用该上界，迟到记录在刷新后可见。序号上界不会冻结用户之后修改的归属。
- [ProjectContext](../internal/store/project_context.go) 按需读取区间内的会话证据，回溯只接纳唯一且在范围内的前序请求。[ProjectFollowups](../internal/store/project_followups.go) 另按最新数据复用 [CostRecheck](../internal/store/cost_recheck.go)，检查跟踪目标、项目归属与跨日样本，不受排行榜时间区间限制。
- [桌面接口](../cmd/seikogw/project_health.go) 连接本机数据库与 [项目列表和详情](../frontend/ProjectHealthPanel.tsx)。[证据区](../frontend/ProjectEvidence.tsx) 展开后才读取会话和复查结果。运行 `go test ./cmd/seikogw -run '^TestDesktopProjectHealthJourney$' -count=1` 可在临时数据库验证这条路径。

## 上下文结构和重复携带

- [requestshape](../internal/requestshape) 按五部分测量最多 2 MiB 的 JSON 对象，记录分类版本。单次测量先校验版本、范围和分项之和，跨请求累计用 64 位整数。Profile 按请求时间和入库顺序保留峰值与最近有效样本，另计持续偏大的请求次数。无需保存原文。
- [会话证据](../internal/store/session_context.go)在一次遍历里更新相邻请求、携带索引和结构统计。日报只查当天榜内会话。复盘按同一快照解析完整会话，支持跨天、父请求关联和分页外样本。两种统计均不写新表。
- [携带索引](../internal/store/session_carriage.go)用调用编号与结果摘要区分结果，最多一万种组合。每个请求对同一结果只计一次。名称冲突时隐藏名称，大小未知或矛盾时只计次数，不进额外字节榜。单次工具摘要达到 128 项时也标记可能不全。
- [界面](../frontend/ContextProfile.tsx)复用[组成和范围计算](../frontend/contextMetrics.ts)。调整前后按各组实际样本数算均值，先算差值再舍入。跨分类版本的请求分开处理。只读接口通过[白名单](../internal/agentdata/context.go)导出计数和体积，不序列化整份本机报告。

### 增长时间线

- [Sequence 和 Difference](../internal/requestshape/growth.go)按请求开始时间、入库顺序处理同一会话。保留两个相邻样本和最晚结束时间，等下一次开始才确定重叠。缺少有效结构或时间、分类版本不同以及时间重叠时不计算变化。按毫秒保守判断，结束与开始落在同一毫秒也算重叠。日报从 `session_busy` 索引补充跨零点的结束时间，不带入昨天的体积。
- [SessionGrowth](../internal/store/session_growth.go)在快照内的会话索引上计算序号、前序最晚结束和下一次开始，仅读取目标页及前一条事件。换页仍能对照相邻请求。分页限制的是事件解析与传输，排序仍需处理整段会话的索引行。[GrowthTimeline](../frontend/GrowthTimeline.tsx)校验快照、页边界和全局序号，页内选点复用已加载的记录。
- 点追踪时，[SessionCarryTrail](../internal/store/session_carry_trail.go)按同一快照扫描工具摘要，复用调用编号和结果摘要索引。桌面通过本机记录编号查看前后样本，MCP 只提供聚合数据与固定建议。

### 上下文优化助手

- [增长判断](../internal/requestshape/spike.go)复用相邻请求比较，只保留两次待核对的增长和一个展示样本。比较在下一次请求开始后再确认，遇到缺测、重叠或不同分类版本就结束当前观察。优先展示连续两次仍偏大的增长，再按净增长和发生顺序选择。完整会话的序号可打开时间线，日报中的序号不能用于整段会话。
- [建议排序](../internal/store/context_coach.go)只引用同一份报告中的重复结果榜、增长记录和突出类别，无需额外查询。优先级依次为频繁携带、持续增长、长期占比较高、其余增长。每类最多一条。[桌面提示](../frontend/contextCoach.ts)只取固定语句和统计数字。样本链接单独使用。[只读 MCP](../internal/agentdata/context_advice.go)投影固定枚举和数字，不提供工具名、请求序号和复查操作。
- [桌面回归](../cmd/seikogw/coach_journey_test.go)在临时库验证跨日定位、工具结果复用、标记、换模型排除、重新打开与清除。运行 `go test ./cmd/seikogw -run '^TestDesktopCoachJourney$' -count=1`。

## 从会话证据到调整前后复查

- [会话观察](../internal/store/session_findings.go)延迟一条请求再判断相邻样本，排除时间重叠。输入与缓存检查复用入口、模型、账号、协议和配置证据。[优化建议](../internal/store/cost_opportunity.go)从工具重复携带和可比请求中选取一个例子。日报仅按[当天范围和入库快照](../internal/store/daily_opportunities.go)读取前五会话的证据，跨天复盘复用相同选择逻辑。
- [观察标记](../internal/store/cost_watch.go)按本机会话键保存在 SQLite，记录会话键、入库水位、毫秒时间及可选的目标分类。旧表增补目标列，空值沿用整体消耗复查。重复创建不会覆盖旧标记，删除要匹配创建时间。概览默认只查标记和名称，点「看变化」时再校验所选标记的时间和目标。进入会话或手动刷新时，[复查查询](../internal/store/cost_recheck.go)在两个水位分别解析会话归属，先检查时间重叠，再按基准侧最近一条合格请求固定条件。新入库但早于时间切点的请求不能充当后续样本。
- [桌面面板](../frontend/CostCheckPanel.tsx)独立刷新复查结果，保持原复盘的历史快照。建议和前后样本都可以在对应快照打开。只读 MCP 通过[独立字段映射](../internal/agentdata/optimization.go)提供建议，不暴露本机链接和观察标记。
- 用 `go test ./internal/server ./cmd/seikogw -run '^Test(NativeCodex|Desktop)CostJourney$'` 核对原生订阅的受限指标、旧日报和实时标记的边界。测试使用模拟响应和临时数据库。

## 本机 Agent 的只读通道

- [桌面授权](../cmd/seikogw/agent_access.go)只在显式开启时创建授权实例并持有独立 Store。金额权限单独控制。停用或更改权限时先取消授权、关闭监听和现有连接，再等待已有查询收尾并关闭 Store。应用退出不保留授权，隐藏窗口仍运行。
- [同一可执行文件](../cmd/seikogw/desktop_main.go)在 Wails 初始化前分派 `mcp`。代理使用[官方 Go SDK](https://github.com/modelcontextprotocol/go-sdk/releases/tag/v1.9.1) 的 stdio 传输，仅注册五种工具。单帧上限 64 KiB，不启动 HTTP，不读取用户数据库。每个代理只连接一次，不能跨授权自动重连。
- [本机通道](../internal/agentmcp)使用 `~/.seikogw-mcp/v1.sock`。目录权限 0700，套接字权限 0600，双方检查系统用户。目录锁防止第二份应用接管已有实例。授权面向同一系统用户，不能隔离同账号下的不同应用。最多八条并发连接，每条连接顺序处理。空闲连接可保留，收到首字节后三秒内必须完成限定长度的请求。代理查询超时十二秒，取消会断开正在等待响应的连接。未接入上下文的存储查询可能继续收尾，关闭通道后不能再发送结果。
- [数据投影](../internal/agentdata)独立于 Wails。每条连接有自己的 Reader 和两组临时引用。使用 Store 的 DailySpend、SessionReview、ActivityContext 和 SessionProgressThrough 等查询，详情沿用列表的入库水位。只读指工具不修改用户记录或配置，Store 仍可能维护本地会话索引。原始事件和存储层对象不会交给代理。连接数、调用数和最近调用时间只在当前授权内存中保存，不记录提问。
- [实测流程](MCP.md)覆盖真实子进程、跨连接拒绝和权限变更。MCP 通道与设备共享、扩展的页面权限、一次性 AI 分析分别管理。

## 桌面扩展的运行边界

[扩展注册表](../internal/extensions)解析用户选择的目录，将清单与所用文件一起计算摘要。登记与授权保存在本机，插件代码和临时实例标识不写入登记文件。启动和重载会重新核对摘要。前端从同一份启用清单构建页面、命令和固定入口。

[桌面入口](../cmd/seikogw/extension_page.go)只接收扩展与页面 ID。每个实例使用独立的[非持久 WebView](../internal/extensionview)。原生回调绑定窗口，Go 保留实例身份。网页收到主题、公开标识和 MessagePort，无法自行指定访问身份。重载、停用、换授权、关窗与退出均取消实例上下文。

[消息处理](../internal/extensionbridge)限制方法、时段、并发和频次。用量查询沿用 Store.Activity 的出口口径，仅汇总 DTO 经过消息端口。工单走另一条路径，由桌面读取当前请求的 AnalysisPreview 并填充纯文本模板，JavaScript 页面无权索取单条记录。参见[使用与验收](EXTENSIONS.md)。

## 从请求到工作台

1. 网关按协议提取流结束标记与标准化的生成停止原因。insight.Event 同时保留 HTTP、StreamEnd、Generation 和计量。Result 负责结果分类，Incident 选取主要提示，CompareLater 核对后续七天的观察证据。工具交接不代表执行成功。
2. 桌面端只在用户选择项目时获取本机资源身份。Git 使用公共目录，HEAD 另记。store 在本机映射成短标识，按需创建辅助表。原有 v11 project_links 缓存显示名与短标识，另存版本。更名在事务中更新。读查询优先关联任务，再关联专属启动器。旧显示名不作身份推断。跨盘复制和重新克隆需要重新核对归属。
3. store 按时间范围读取出口事件。metering 的 PortfolioBuilder、Drivers、Variants 和 HealthWindow 生成汇总。桌面 API 传递汇总与有限样本 ID，用户点开才读取请求。首页以 rowid 上限约束多次读取，跨日、手动刷新或项目修改后重读。它无法保证多次查询之间配置永远不变。
4. 设备中心按远端服务归组授权。在线依据近期观测，过期状态需要复查。中转不重复计价，设备用量摘要单独展示。设备名称仅用于显示。

### 原会话进展与当天统计

- Store.SessionProgress 从 Evidence 反查原请求，sessionKeys 核实作用域与唯一父响应。progressAt 在固定快照上按发起时间遍历同会话，insight.Progress 区分主调用、辅助、未知和重叠。brief.Builder.Related 只补充数量，不复制时间线标识。原线路按 CompareLater 独立核对。
- SessionReview 同步调用 insight.Handoffs 和 carriageIndex。前者将一次工具提议与最早结果配对，后者按调用编号和结果摘要统计跨请求体积。两者各限制一万种键。原始参数、返回正文和工具调用编号不随报告输出。
- DailySpend 复用 HomeActivity 的当地日界、截至毫秒和 rowid 上限。只补查当天缺显式会话的父链，跨日父节点用于归属。会话名在本机读取。日报与会话均用 metering.Attribution 分组并保留用量与费用样本。日报分享重查数据，按用量生成编号，每次预览的编号只适用于该份摘要。
- 用 `go test -race ./cmd/seikogw -run 'Test(SessionProgressJourney|TraceCostJourney|DailyPreview)$'` 在临时库核对从失败请求到工具配对、从日报到原请求以及分享边界。

### 从本机快照到一次分析

- **会话**。store 的 SessionReview 从同一快照的 sessionMembers 汇总出口记录。metering.SessionBilling 按事件当时价格解释已计价部分。用途、实际目标、结果独立排名。SessionMatch 与 SessionSample 根据会话和快照重查，避免把时间线页当全集。
- **诊断**。DensityWindow 按时间选择同条件的较早参照。QualityWindow 从同一线路的相邻时段收集入口条件与结果，分组不使用回退、出站档位或失败状态。最多 4,096 组，展示前 50 组，溢出时保留证据不足。decompose 用两期共有组各自的平均份额加权，分别计算组内完成率变化和构成变化。两期各至少匹配 20 条、覆盖 80%、各共有组每期至少 5 条且未溢出，才给出方向提示。下降 10 个百分点为提示阈值，不能推断因果。
- **交接**。桌面 AnalysisPreview 重新查询来源，internal/brief 生成 seiko-brief/1。多选按点击顺序校验 2～5 个唯一会话键，在同一快照逐个复用 SessionReview，先保留总计和每个会话的依据，再按字节上限裁剪可选样本。Text 为最多 400 字的问题预留空间，改写问题不改变数据或编号。仅 Text 带问题，JSON 仅含数据。会话标题、原始标识映射和范围选择保留在本机。React 的 Brief 按需加载预览，打开证据返回已有请求详情。
- **发送**。AnalysisTargets 从目录生成可选档位。前端串行更新本机预览，PrepareAnalysisWithLimit 校验档位并构造固定指令和文本摘要，将授权范围与会话顺序、问题、目的地、配置、凭证版本、模型与所选上限、请求内容绑定。旧版 PrepareAnalysis 仍最多授权 1,024 Token。ConfirmAnalysis 原子消费一次性编号，重建并比对后直发一次。每个桌面实例最多一个待确认预览或一个在途请求。过期、撤销和失败都需重新预览。请求体限 64 KiB，响应体限 512 KiB，解码后的回答限 64 KiB。仅上游明确返回 length 时标记截断。HTTP 429 最多解析 8 KiB 错误信息，只展示已知错误码对应的本地提示和有效的限速等待秒数。禁用重定向、环境代理、自动重试和工具执行。不会写入网关事件流。详见[用户确认与费用](ACTIVITY.md#把证据交给-agent)。

#### SQLite 查询抽样

在 Apple M4 Pro 上用临时库各测一次，单位为毫秒。会话每 50 条一组，线路复核命中约 1/20。首次包含按需建索引，不含造数，未清空操作系统缓存。两项首次耗时来自各自的基准，不代表应用启动速度。

| 出口记录 | 首次会话列表 | 再查列表 | 单会话复盘 | 首次线路复核 | 再查线路 |
| ---: | ---: | ---: | ---: | ---: | ---: |
| 1,000 | 31.63 | 2.95 | 1.15 | 14.30 | 0.34 |
| 10,000 | 189.2 | 6.46 | 0.71 | 101.55 | 7.44 |
| 100,000 | 2,397 | 37.65 | 0.73 | 626.34 | 34.71 |

复跑 `go test ./internal/store -run '^$' -bench '^Benchmark(SessionReview|QualityReview)$' -benchtime=1x -count=1 -v`。单会话长度、命中率和磁盘状况会影响结果。长历史首次建索引仍可能有明显等待。

### 实时、会话与环境证据

- 网关的 LiveMonitor 仅存活动中的结构化摘要，最多 128 条明细，溢出保留总数。终态沿用已有日志落库。前端仅在页面可见时轮询，后台提醒读取水位和有界时间片，最早样本过期后重新计数。菜单栏按本地自然日维护增量游标，同毫秒按行号确定最近调用。
- 会话索引按需增量建立。作用域包含设备、客户端、内置入口、任务与启动器版本。数据库保留原有摘要，查询出口按作用域生成公开会话键。递归查询仅接纳同作用域、同快照下唯一的父响应。列表按 30 条分页，时间线多读一条作为相邻比较依据。项目汇总与按日比较只统计有直接标识的会话，历史详情与会话中心支持父链补全。
- 项目关联使用预览修订值校验和事务。基线仅保存名称与原请求引用，最多 100 条。Go 层按观察到的请求比较，性能窗口按需读取。导出只放行已审阅的字段、状态和有限枚举，不复制任意值。
- 合成数据基准可运行 `go test ./internal/store -run '^$' -bench '^Benchmark(Sessions|Environment)$' -benchtime=1x`。会话耗时包含已建索引的列表和首个详情。单条核对与时段汇总分列，十万条汇总可能需要数秒，不在后台轮询时自动计算。

### 在本机测量查询

运行 `go test ./internal/store -run '^$' -bench BenchmarkWorkspace -benchtime=1x -count=1 -v`。临时 SQLite 含四个同名身份，每 500 毫秒一条。以下为 Apple Silicon 上一次顺序测试的毫秒数，数据库已打开，未计桌面渲染。各列查询独立计时。

|记录|首页|闲时|项目总览|切换项目|最近一小时|按项目筛失败|配置|费用|诊断|
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
|0|0.70|0.015|0.05|0.04|0.03|0.06|0.03|0.05|0.04|
|12|0.61|0.015|0.15|0.17|0.16|0.11|0.17|0.16|0.30|
|1,200|13.9|0.020|13.2|12.4|12.9|7.1|12.6|12.1|34.7|
|10,000|110|0.023|110|106|78|59|101|112|121|
|100,000|991|0.019|986|941|70|564|945|1086|947|

最大规模下，整组查询累计分配约 2640 MiB，末次采样 Go HeapAlloc 约 3 MiB。未测峰值与应用 RSS。无新增记录时首页只检查水位。新增记录后的范围聚合仍需解析事件，项目筛选不能消除这部分开销。优先评估增量汇总及失效条件，再决定是否持久化缓存。

## 日常活动

请求从已授权的启动器、任务或客户端入口进入网关。专属启动器基于本次进程内的授权关联到客户端，共享请求保留未知身份。网关把协议尝试、计量和可选的 StreamRequested 写入同一条 insight.Event。Journal 批量写入 calls，队列满或存储异常时可能缺记录。

[Store.Activity](../internal/store/activity.go) 以最大 rowid 固定追加边界，按时间和 rowid 倒序，联结当前 project_links。先匹配范围、标识和结果，再通过 metering.Totals.Add 汇总全部命中项。只返回指定页，页面内再串联会话、分析上下文变化。Usage 保留原有千条分页，复用同一统计实现。快照不冻结以后更改的项目关联。

[Desktop.Overview](../cmd/seikogw/activity.go) 按本机日历确定起止时间。前端页面可见时每 12 秒检查一次，日期和尾序号均未变化则跳过聚合。近期记录不足八条时按同一写入边界向前补齐。时间索引支持日期范围，按 JSON 字段跨全部历史查找仍有扫描成本。

[Home](../frontend/Home.tsx)、ActivityPanel 和 RequestList 共用 RequestDetail。activityIssues 只对结构化记录做展示分类和有限的后续匹配。查看诊断不会触发外部模型调用。评测模块按需加载。

## SeikoBench 离线验收

[命令入口](../cmd/seiko-bench/tasks.go)读取[内置任务](../benchmarks/README.md)，与桌面、账号和网关运行状态解耦。编译候选时才使用题目指定的历史项目依赖。执行器不生成补丁。

1. [Load](../internal/bench/task.go) 校验任务与断言清单。[Prepare](../internal/bench/local/snapshot.go) 只导出固定提交的指定文件，不使用关联当前 HEAD 的审查工作区。
2. [Execute](../internal/bench/local/execute.go) 给每个候选创建独立临时副本。应用补丁后比对整个源码树，只有明确列出的实现文件可变。验收端再注入测试、编译、运行并复查文件。超时、取消、构建错误和环境缺失各自保留状态。
3. [Suite.Read](../internal/bench/compare.go) 检查测试事件完整性。[Record 和 CompareRuns](../internal/bench/local/experiment.go) 记录运行条件、检查是否可比，再复用旧版的逐项差异逻辑。缺少实验条件的旧日志仍只做断言对比。

公开样例用于回归和对照，不提供防作弊环境。Git 导出不附加提交历史，临时副本不能限制宿主访问。真实模型执行和不受信任代码的隔离执行均不在该流程内。

## SeikoBench 实验

[CLI](../cmd/seiko-bench/experiment.go) 选择执行器。[实验核心](../internal/bench/experiment) 只依赖任务、快照、验收和轻量 Trace 数据类型。纯 Mock 可独立运行。打包本仓库的完整命令会链接网关适配器，无需桌面应用或持久账号。

1. Build 固定任务起点和条件，每对相邻轮次包含两个档位。Execute 给受限数量的工作协程分配独立槽位。取消时保留未开始的计划项。
2. Runner 取得任务说明、快照目录与配置。生成目录随轮次清理。仅匹配当前任务内置样例的完整字节可自动执行。验收从原始快照再次创建副本，忽略生成目录中的写入。
3. [回环适配器](../internal/benchbridge) 每轮单独建临时服务、凭证与 insight.NewRun。server.NewTracked 只启用次数限制。入口请求和尝试分别计数，接收端独立解码模型与档位。受控客户端在单轮内顺序发请求，轮次间可以并发。
4. Summarize 按任务与重复编号配对，方向固定为 medium 到 high。复核配置摘要、候选、完整验收、工具链和 Trace。相同补丁跨重复出现不同断言时排除相关配对。摘要只能核对一致性，不能认证记录提供者。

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
    B --> CLI{"Cobra 解析命令"}
    CLI -->|帮助或版本| OUT["打印并退出"]
    CLI -->|无参数或 start| P["loadConfig() 定位数据库并创建目录"]
    P --> Q["store.Open() 迁移数据库，Catalog() 读取服务商和凭证引用"]
    Q --> C["config.LoadCatalog 按名称或 ID 绑定启用的凭证"]
    C --> R["关闭 SQLite 连接"]
    R --> D["server.New(cfg) 创建 gateway 并注册路由"]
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
    B --> F["检查限流并扣除一次请求额度"]
    F --> G["pool.pick 按模型和场景选择上游"]
    G --> C{"adapt 选择协议"}
    C -->|原生| H["使用上游凭证发送请求"]
    C -->|转换| D["完整历史转换成 Chat"]
    D --> H
    H -->|原生返回 405 或 501 且允许降级| D
    H -->|网络错误、429 或 5xx| X["更新渠道状态，排除已尝试目标"]
    X --> G
    G -->|无可用候选| Y["返回错误"]
    H -->|成功响应| I{"上游返回 SSE？"}
    I -->|否| J["forwardJSON：回传或转换 JSON"]
    I -->|是| K["forwardStream：透传或转换 SSE"]
    J --> L["客户端收到响应"]
    K --> L
    J --> M["处理结束时记录请求统计"]
    K --> M
```

重试只会选取这次请求尚未尝试的候选。拿到成功响应并进入回传后，这条响应由选定的上游继续完成。

## 配置归属与请求结果

共享启动器安装时独立生成配置版本与入口授权。先准备私有文件与处理器，最后原子发布脚本。入口校验后才向请求 context 写入版本、客户端和预期模型。每版用原子指针保存最近结束的请求摘要，详情从已有日志按 ID 读。旧授权随网关停止清理。版本不从凭证派生，活动记录不包含凭证。

复用 SSE 分帧器，observeEnd 观察已解析的上游事件。Wire 保存各次 HTTP 证据，Event.Status 保存网关处理结果，StreamEnd 保存结束证据。insight.Event.Result 在读时统一推导活动结果。观察不会改变转发、重试和计价。Doctor 在进程内经过网关验证，模拟数据不进入桌面活动。

Store.FollowUp 仅在点击时按主键取原事件，再用 by_time 限定 7 天。按开始时间向前检查候选与重叠，CompareLater 区分同条件完成、条件变化、仍异常与证据不足。查询成本随窗口内记录数增长。活动写队列有界，未落库的记录无法参与核对。

## 请求诊断

网关把连接、响应格式和流处理错误转换为有限的失败类别。读取事件时，`insight.Event.Explain` 结合类别与最后一次可核实的外部响应生成本机解释。尝试链截断或不完整时不推测最后状态。旧记录只匹配已知固定提示。界面和分享摘要共用这套解释，避免把任意上游文本作为模型指令发出去。

`store.Diagnose` 按错误类别和协议路径区分相同 HTTP 状态。相似问题用于减少重复行，恢复判断仍由独立的后续查询负责。单次请求主动勾选关联分析后，`store.RequestContext` 在同一记录快照下读取邻近统计、会话索引和后续结果。`brief.Builder.Related` 只投影可分享字段，本地跳转标识不进入分析正文。发送准备阶段沿用预览快照，期间新增记录留到下次分析。

## SSE 读取与转换

```mermaid
flowchart TD
    A["forwardStream 读取上游字节"] --> B["feed 按空行拼出完整事件"]
    B -->|JSON| C["解码为 OpenAI ChatCompletionChunk"]
    C --> D["readChunk 记录首段和用量，readResponsesEvent 提取 Responses 用量"]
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

## SQLite 升级流程（当前 v4）

[store.Open](../internal/store/providers.go) 在对外提供 Store 前调用 [migrate](../internal/store/migrations.go)。版本号保存在同一个 SQLite 文件的 user_version 中，独立于软件发布版本。

```mermaid
flowchart TD
    A["开始事务，读取 user_version"] --> B{"版本范围有效？"}
    B -->|否| R["回滚、关闭连接并报告错误"]
    B -->|是| C{"还有未执行的步骤？"}
    C -->|否| D["提交事务，读取配置"]
    C -->|是| E["执行下一步，v1 创建或核对 providers"]
    E -->|失败| R
    E -->|成功| F["在同一事务写入新版本号"]
    F -->|失败| R
    F -->|成功| C
```

版本 0 兼容空库和第 10 课未标记的旧库。v1 检查三列、主键和非空约束，保留原记录。v2 增加稳定 ID，v3 拆分 api_keys 并迁移旧环境变量引用，v4 为服务商与凭证分别增加开关。后续步骤追加到 migrations 末尾，已发布的顺序不可更改。一次启动的待执行步骤共用同一事务，内部 SQL 都通过 tx 执行。用 `go test -v ./internal/store -run TestMigrat` 验证旧库重开、失败回滚和拒绝未知版本。

## 桌面端的任务计量路径

```mermaid
flowchart TD
    A[客户端] --> B[本地鉴权与任务预算]
    B -->|超限| C[返回 429]
    B -->|允许| D[模型映射与上游选择]
    D --> E[转发和流式回传]
    E --> F[提取用量并按价格快照估算]
    F --> G[更新任务累计费用]
    G --> H[异步批量写入 SQLite]
    C --> H
    H --> I[最近 1000 条记录的诊断与模拟]
```

任务由用户手动开启。Git 关联读取所选仓库的当前版本，不会持续跟踪提交。费用模拟沿用历史 Token 数，实际切换模型后的用量可能变化。

## 目标架构（规划）

桌面端、托盘、CLI 是同一套配置的入口。桌面应用优先支持 macOS，CLI 面向脚本和项目启动。直连流量不经过本地代理，无法生成完整的请求报告。

```mermaid
flowchart TB
    UI["桌面与托盘"] --> M["本机管理接口"]
    CLI["命令行"] --> M
    M --> CFG["校验配置并发布新快照"]
    CFG --> DB[("SQLite 配置与统计")]
    M --> KC["本地 SQLite、环境变量引用与独立授权文件"]
    APP["编程工具"] -->|网关模式| GW["本地代理"]
    APP -->|直连| UP["授权的模型供应商"]
    CFG --> GW
    GW --> CH{"手动开关、能力和健康满足要求？"}
    CH -->|否| REJ["拒绝并说明原因"]
    CH -->|是| PRE["检查授权与预留预算"]
    PRE -->|超限| REJ
    PRE -->|允许| SEND["选定渠道并读取凭证"]
    KC --> SEND
    SEND --> UP
    UP --> RESP["转发增量、汇总用量并结算"]
    RESP --> APP
    RESP -.-> Q["有界观测队列"]
    Q --> WORK["后台聚合、分类和批量写入"]
    WORK --> DB
```

## 一次任务如何拆成多次请求（规划）

```mermaid
sequenceDiagram
    participant C as 编程客户端
    participant G as 本地网关
    participant U as 已授权的上游
    participant O as 本地分析器
    C->>G: 请求 R1，分析任务
    G->>U: 尝试 A1
    U-->>G: 429，尚未输出给客户端
    G->>U: 尝试 A2，使用允许的备用凭证
    U-->>G: 请求调用读文件工具
    G-->>C: 转发工具调用
    G-->>O: R1 有两次尝试，关联调用 ID
    C->>G: 请求 R2，携带工具结果
    G->>U: 尝试 A3
    U-->>G: 流式回答和累计 usage
    G-->>C: 转发增量
    G-->>O: R2 的用量、延迟和关联信息
    O->>O: 汇总两次请求与三次尝试
```

- **标识与归属**。记录 request ID 和 attempt ID。应用、项目、会话只在有可靠来源时归属；不确定的推测与已确认关联分开展示。模型提出工具调用与客户端返回结果是两个事件。
- **同步边界**。身份验证、授权、硬预算预留和结算不能依赖异步日志。用户主动禁用的凭证不会因冷却结束而重新启用。开始转发后不能换上游重发。
- **异步边界**。观测队列有容量限制。队列满时优先舍弃可选诊断明细并累计丢弃数量，退出时限时刷新。默认事件只带元数据，正文调试需要单独开启。
- **费用口径**。按供应商归一化普通输入、缓存读写和输出。保留价格版本与币种，缺失用量或价格标为未知。详见[产品示例](PRODUCT.md)。

## 运行中刷新上游

```mermaid
flowchart TD
    A["网关进程收到 SIGHUP"] --> B["重新加载 SQLite 与启用凭证"]
    B -->|失败| C["记录错误，继续使用旧池"]
    B -->|成功| D["构建新池，原子替换指针"]
    D --> E["后续选路使用新池"]
    F["已选路的请求"] --> G["重试和结果回写继续使用原池"]
```

一次刷新会重置上游冷却和轮询分数。网关的鉴权、请求额度、统计和 HTTP 客户端保持不变。已经进入处理流程的请求可能继续使用旧凭证。重新设置进程环境变量仍需重启。

## 统一网关的运行边界

`Desktop.directory` 从可用账号与同步缓存构建模型，`Group.Model` 校验成员并取协议能力交集。隐藏、缺失或重复的成员会使整组暂停发布。统一组只引用具体模型，不能嵌套。`Group.Targets` 复制已绑定的目标并保留真实上游模型。客户端授权按公开模型 ID 过滤，一个 ID 可以对应多条线路。

`pool.pick` 在同一优先级按权重分配。订阅先于付费 API，后者须显式同意。429、服务端错误或传输失败可能触发下一条线路，已开始回传的流不会重放。冷却和探测归当前请求池管理，已上报的额度截止时间按授权共享。历史事件保存尝试摘要，费用只按最终响应估算。

## 桌面工程评测

`frontend/navigation.ts` 管理入口与显示顺序。`frontend/bench` 分开处理示例、任务、创建、记录、证据和运行进度。Wails 只负责传递结构化数据和系统对话框。

1. `BenchExamples` 读取嵌入题库，预期差异由 `bench.Diff` 计算。测试在完整仓库用四份样例逐项复验。导入只向 `BenchImport` 传递已选择文件的内容，`experiment.Decode` 丢弃外部汇总。CLI 与桌面共用 `Summarize`。
2. `BenchPlan` 固定模型、模拟线路、执行器及档位。选择仓库会使之前的计划失效。开始时消费一次计划编号，检查 Git 历史与源码摘要，用离线 Go 环境检查依赖。额外工具查找由桌面上下文显式开启，进程的 PATH 保持原值。
3. `ExecuteWithProgress` 并行运行，回调按索引更新进度。桌面会话单独加锁，在每次状态变化和验收完成时原子替换 v1 检查点。独立临时入口和模拟接收端由 `benchbridge` 创建，日常网关与账号存储不参与评测。
4. 前端仅在运行期间轮询进度。完成、重开或重新进入时从本机检查点重算历史。异常退出后未结束的记录标记中断，缺失的行为证据保留未知。重跑必须重新选仓库、预览和确认，分配新 ID。

报告中的实验计划约束每个轮次，生成与验收分别携带独立编号、所属轮次和补丁摘要。相同补丁可以多次验收。工程比较、生成路径、计量、费用和时间分开呈现。绑定和摘要只检查内部一致性，文件来源仍由用户判断。
