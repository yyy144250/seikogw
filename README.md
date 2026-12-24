# SeikoGW

**在 Mac 上统一管理 AI 编程工具用到的模型、任务和费用。** 通过本地网关，可以让 Codex CLI 和 Claude Code 同时使用不同的模型，分别设置请求上限，再按任务查看 Token 消耗和估算费用。

[English](README.en.md) · [下载 macOS 桌面版](https://github.com/yyy144250/seikogw/releases) · [安装说明](#下载与安装) · [CLI 快速开始](#快速开始) · [架构与请求流程](docs/ARCHITECTURE.md) · [开发路线](docs/ROADMAP.md)

## 界面预览

以下截图来自 macOS 开发版，使用演示数据。预发布版可用功能以 [Releases](https://github.com/yyy144250/seikogw/releases) 为准。

### 任务中心

让 Codex CLI 重构登录模块，同时用 Claude Code 审查接口变更。两个任务各用一个专属启动命令，分别统计用量。图中重构任务已受理 18 次请求，还剩 12 次。

![任务中心同时管理两项编程任务，分别显示请求上限、费用、最近调用耗时和成功率](docs/screenshots/tasks.png)

<details>
<summary>操作演示 · 给一个任务追加 5 次请求，另一个任务的预算保持不变</summary>

![重构任务用完 18 次后追加到 23 次，审查任务保持 8/15](docs/screenshots/budget.gif)

</details>

### 模型库

按供应商和账号查看自动同步的模型。给客户端分配模型前，可以先对照协议和上下文窗口。关闭某个模型后，统一网关会停止转发该模型，独立线路不受影响。

![模型库按 OpenAI 和 Anthropic 两个来源分组，列出协议、上下文窗口和模型开关](docs/screenshots/models.png)

### 用量分析

先看 Token 走势，找出用量集中的时段，再切到「任务」或「会话」查看明细。费用按已配置的单价估算，未计价的请求也可能产生费用。

![用量概览展示输入和输出 Token 的小时走势、缓存占比、响应耗时和估算费用](docs/screenshots/usage.png)

## 请求从哪里走

```mermaid
flowchart LR
  A[Codex CLI] --> G[本机网关]
  B[Claude Code] --> G
  G --> R[模型目录与路由组]
  R --> P[API 供应商]
  R --> S[本机订阅]
  G --> D[另一台 Mac 的共享网关]
  D --> U[已授权的 API 模型]
  G -.请求计量.-> T[任务中心与用量分析]
```

本机执行工具和文件操作。选择远端模型时，请求内容会经过共享电脑，模型调用费用由共享端账号承担。只读统计需要单独授权。

## macOS 桌面版

### 下载与安装

在 [GitHub Releases](https://github.com/yyy144250/seikogw/releases) 选择版本，展开 Assets。Apple 芯片的 Mac 推荐下载以 `macOS-arm64.dmg` 结尾的安装包。打开 DMG，把 SeikoGW 拖到 Applications 文件夹，然后推出磁盘映像。也可以下载 ZIP，解压后将应用拖入「应用程序」。升级前请先从菜单栏退出旧版。

如需校验，请下载同版本的 `SHA256SUMS.txt`，在下载目录运行 `shasum -a 256 SeikoGW-*.dmg`（ZIP 请替换扩展名），与文件中对应名称的值核对。

当前测试版采用本地临时签名，未经 Apple 公证，macOS 可能会阻止打开。应用会把手动保存的 API 密钥及订阅授权凭证明文存放在当前用户目录。请勿分享本机配置和备份文件。

### 检查更新

从 v0.1.0-beta.2 起，桌面发布版启动时和运行期间每 24 小时查询 GitHub 公开版本信息。遇到匿名 API 限流时会尝试公开 Atom 订阅源。正式版只提示正式版，测试版也提示后续测试版。可在「设置 → 软件更新」关闭自动检查或手动检查，本地开发版仅支持手动检查。

发现新版时点击顶部提示，在设置中查看发布说明或下载匹配本机架构的安装包。下载和替换均由用户决定，应用不会自行退出或覆盖文件。使用 beta.1 的用户请先从 Releases 手动升级一次。

### 从源码构建

使用 Node.js 22.22 或更新的 22.x 版本，执行 `make package-macos VERSION=v0.1.0-beta.3` 可从当前 Git 提交构建本机架构的 DMG、ZIP 和校验文件，产物位于 `dist/`。未提交的更改不会进入安装包。

维护者推送版本标签（如 `v1.2.3` 或 `v1.2.3-beta.1`）后，GitHub Actions 会在 Apple 芯片上测试、构建、挂载验签并发布。带 `alpha.N`、`beta.N` 或 `rc.N` 后缀的版本标为预发布，普通分支推送不会触发发布。

首次构建需要 Go 1.26+、启用 cgo、Xcode 命令行工具和 Node.js/npm（建议 Node 22）。在仓库根目录执行 `make desktop-open`，后续直接 `open bin/SeikoGW.app`。这是本机构建和临时签名的开发版。界面使用 Wails、React、TypeScript 和 Vite，品牌图标来自 [Lobe Icons](https://github.com/lobehub/lobe-icons)。

1. 在概览中选择快捷入口或自定义 OpenAI 兼容地址。保存后展开供应商添加密钥。桌面端默认将新密钥明文存入本机 SQLite，能读取数据库或备份的人可取得密钥。也可选择环境变量。旧版外部凭证需点击「补填密钥」重新输入。
2. 在模型库按需获取模型，或在本地网关直接选择供应商。可限制一个模型 ID，也可以留空按原名转发。桌面网关只绑定回环地址，每次启动生成独立的访问密钥。
3. 需要估算费用时，先在本地网关配置模型别名、目标和每百万 Token 的美元单价，启动路由模式。在「客户端接入」生成独立启动命令，或复制地址和本次访问密钥到兼容客户端。退出网关后重新生成命令。
4. 在「任务中心」为每个 Codex CLI 或 Claude Code 任务选择模型、设置上限，创建后打开终端或复制命令。只有通过该命令发起并经过网关的请求归入此任务。重复使用同一命令会共用预算。任务入口随网关停止而失效，自行打开的终端不会随入口结束而被强制终止，托管的审查和并行检查会收到取消信号。原有「用量分析 → 任务」可归集没有独立任务入口的网关请求。
5. 关闭窗口后网关可在菜单栏继续运行。要断开连接，请停止网关或退出应用。
6. 桌面和 CLI 默认共用 SQLite，但各自监听端口。桌面版不继承 CLI 路由策略。桌面修改开关会更新当前桌面上游池，解析失败时暂停转发。CLI 修改后点右上角刷新。独立 CLI 网关仍需另行发送 SIGHUP。

### 定位用量变化（本地开发版）

- 在「用量分析 → 费用变化」选两个 UTC 日期，按模型、客户端、项目或会话查看本机网关已计价小计。先核对两天的计价覆盖率。数量影响按基准日单次均价计算，剩余差额归为均价影响。订阅请求另列次数。估算值不能替代供应商账单。
- 在「桌面网关 → 上下文」选择新请求，查看系统指令、工具定义、消息、工具结果和其他字段的 JSON 字节数。可对比当前筛选页的同会话前序请求和本次协议适配前后差异。仅统计不超过 2 MiB 的结构，无法反推出原文、实际 Token 数或驱动最终发包内容。
- 「本地 Codex」日志可能与网关记录重叠，单独查看。「跨设备」按出口去重，也可查看请求由哪台设备发起。只读统计授权和调用远端模型的授权分别配对。

### 独立预算与跨设备用量（本地开发版）

- 请求次数按受理计数，含上游失败。达到上限后可追加 5 次。金额阈值要求所有线路均配置单价，按已结算的估价限制后续请求，最后一笔可能超过阈值。重试或缺少计量数据会暂停后续请求。订阅模型请使用次数上限。
- 在「用量分析 → 跨设备用量核对」选相同的 UTC 日期。其他电脑点击「生成本机摘要 → 复制本机摘要」，汇总电脑每行粘贴一份，点击「合并并核对」。本机自动计入，重复摘要保留同一出口的最新版。外部数据离开页面后清除。
- 摘要包含随机设备编号、版本和每小时的请求及用量数字。仅导入可信设备的数据。相同数据库的副本、未经标记的第三方转发链可能重复计数。

#### 两台电脑在线核对

1. 在提供用量的电脑打开「设备共享」，选择另一台电脑能访问的本机私网 IPv4，点击「开启共享 → 复制只读邀请」。仅通过可信渠道发送，邀请有效 5 分钟，只能用一次，再次生成会替换旧邀请。
2. 在汇总电脑的「设备共享 → 读取其他设备」粘贴邀请并配对。核对两边授权编号。汇总端无需开启共享。对方可以查询任意历史日期的统计，不能调用模型或读取对话。
3. 在汇总电脑选择 UTC 日期，按出口或发起设备筛选并查看同步时间。本页每分钟刷新，也可立即同步。来源离线会标出缓存或未计入，连接成功数与实际出口数可能不同。开发版在后台每 45 秒检查当天摘要，距离上次成功同步至少一分钟时尝试刷新，并逐步补齐前 7 天。摘要内容未变时跳过重复传输。勾选「记住连接」后，每条连接可在本机明文保留最多 8 天的统计摘要。
4. 来源端撤销授权可阻止后续读取，无法收回对方已取得的摘要。汇总端「移除连接」清除该连接的缓存。主动关闭共享会取消全部入站授权。默认共享最长 24 小时，退出失效。关闭窗口可能仍在菜单栏运行。
5. 如需长期使用，共享端开启前勾选「长期共享 30 天」，接收端勾选「记住连接」。正常退出共享端会在本机明文保存共享凭证，重启时尝试在原私网 IP 和端口恢复统计与模型授权，原到期时间和已用次数不变。地址变更、端口被占用、异常退出等情况可能需要重新配对。任务和审查授权不恢复。

#### 不使用真实账号的双机验收（本地开发版）

两台 Mac 使用同一版本并接入能互访的可信私网。无需安装 CLI、填写 API Key 或启动共享端的统一网关。

1. 在共享端「设备共享」选择本机私网 IPv4，点「开启共享 → 复制模拟邀请」。通过私密渠道传到任务端，5 分钟内使用一次。
2. 在任务端「设备共享 → 连接其他设备」选择「调用模型」，粘贴邀请并配对。确认 `seiko-check` 显示「网关就绪」。这里检查授权和路由，不探测供应商。
3. 点击该连接的「新建任务」，确认任务中心已选中模拟模型和 3 次上限，创建入口。点击「发送测试请求」，应看到 `seiko-check-ok` 和已受理 1 / 3。该按钮经过本机任务网关和配对连接，共享端直接返回固定流式数据。不会产生真实模型费用，也不会生成共享端付费用量。
4. 任务卡上「已受理」记录占用的次数，成功率只统计实际发起且已结束的调用。用完 3 次时，连接仍可显示就绪。点「追加 5 次」后应变成 3 / 8，重新发送并查看最近结果。
5. 点击任务卡的远端地址，确认跳回高亮的连接。「查看任务」应只显示关联任务。在共享端撤销该授权，任务端约 15 秒内应显示「授权已失效」并禁用测试按钮。最后结束任务入口、移除连接并关闭共享。

在接收端点击「设备备注」，可把共享地址命名为「家里的 Mac mini」。同一地址和端口的模型与统计连接共用备注。默认退出后清除连接和备注。开发版可勾选「记住连接」，在本机明文保存连接凭证与备注。接收端重启后可继续使用原授权，重新联网会复查连接，不会重发模型请求。临时共享端退出、主动撤销或超过原有效期都需要重新配对。

#### 跨机调用模型（本地开发版）

1. 共享电脑先启动统一网关，再到「设备共享」开启共享，选择 1 至 32 个本机 API 模型（多选需要两端都使用新版开发包），点击「复制模型邀请」。仅发给可信设备。对方可以消耗该账号的付费额度，开发版支持每份授权的总请求上限，默认 30 次，0 为不限。所有选中模型共用次数，授权后收到的推理请求即使失败也计入。此限制与任务上限独立。
2. 接收电脑在「连接其他设备」选择「调用模型」并粘贴邀请。到「模型库」检查远端分组，然后从「任务中心」为 Codex CLI 选择远端模型。请求会经过共享电脑，工具仍由本机执行。API 密钥留在共享电脑。
3. 仅发布支持 Responses 的 API 目录项。不能再次发布远端模型，也不能分享订阅和路由组。撤销会取消在途转发，已发生的调用仍可能计费。接收端可手动移除失效连接。跨设备统计仅计出口，需另建只读统计连接才能看到另一台电脑的用量。

#### 任务中心（本地开发版）

- **进程状态**　同一专属命令可以启动多个终端，分别记录运行与退出。执行端可在等待审批时创建环境变量 `SEIKOGW_APPROVAL_MARKER` 指定的空文件，审批结束时移除。未接入此标记的工具只展示启动器生命周期。退出码为零也不能证明任务通过验收。
- **手机额度卡**　为设有次数上限的任务点「复制手机链接」。链接只监听电脑的 `127.0.0.1`，手机需已有私有隧道将手机本地同一端口转发到该电脑。直接在手机点开未经转发的链接无法连接。链接持有者可在 5 分钟内查看任务名、请求计数、Token 和终端审批状态，并将次数上限提高 5 次，至多生效一次。撤销链接或结束任务可关闭入口。离线时不排队补发，若回执丢失，使用页面内「刷新状态」确认。
- **跨机查看**　在执行电脑单独生成任务邀请，接收端可查看活动任务名、进程和用量摘要。邀请只给可信设备。侧栏会提示需要处理的任务，审批需在执行终端完成。
- **远端审查**　执行电脑开启共享，在有次数上限的 Codex 任务中展开「远端审查」，选择可信仓库并复制邀请。另一台电脑选择「单次审查」配对后可启动或停止一次固定的只读审查。运行时会向所选模型发送代码并消耗额度。最长 15 分钟，执行电脑保留最多 8 KiB 输出，重新邀请或关闭任务后清除。
- **双 Codex 自动执行**　创建两个有次数上限的 Codex 任务，在「并行测试与审查」关联可信仓库，点「并行运行 Codex」。确认后在同一提交的两个临时 Git 工作区检查测试覆盖和代码风险。只读模式可能无法运行需要写文件的测试。核实建议和证据，分别回报，两项通过后点击「确认验收」。未清理的工作区请按提示检查。两项检查共享 15 分钟时限，各自扣减任务预算。
- **手动交接**　在「并行测试与审查」选两个任务和一个 Git 仓库。将两份说明分别交给执行端，回报时选择对应工作区，系统核对 HEAD。结论由人填写，未提交改动、实际命令与结果均不会自动校验。两项任务均结束或网关停止后交接记录清除。

### 查看用量与诊断

- **桌面网关** 按所选时间段汇总，明细每页最多 1,000 条。搜索和任务报告基于当前页。概览下方的进程累计值独立显示。可从会话进入上下文图，点击柱子查看对应记录。费用页按历史价格快照分析高成本、输入增长与重复信号。项目页按已关联的 Git 仓库目录名分组，同名项目会合并。
- **本地 Codex** 每次由系统文件选择器授权最多 64 个 JSONL 文件（按住 ⌘ 多选，同名文件只计一次，展示最新额度快照）。默认打开 `~/.codex/sessions`，按年月日选择会话。文件合计上限 256 MiB，单行 16 MiB，最多一万条用量记录。读取时只提取用量、时间、模型和额度窗口，文件名仅用作会话指纹。快照不写入 SQLite，重新选择会替换快照，清除或离开用量页后丢弃。原文件保持不变。
- 同一份记录可能同时存在于两种来源中，两个来源分开展示。本地统计按累计用量去重，取每次的 `last_token_usage`，缺少计数时跳过。额度来自最近一次有效的 `rate_limits`，可能已过期。这里不查询登录账号，订阅额度不换算成 API 费用。
- 「账号与额度」可主动查询本机 Codex App Server 的登录身份与 ChatGPT 额度。登录邮箱默认打码，结果只在内存中保留，切换登录后请刷新。Codex 桌面端与 CLI 使用不同配置目录时，身份可能不同。客户端中的最近上游由本次网关请求记录提供，不能据此推算订阅余额。
- 「客户端接入 → Codex CLI → 选择模型 → ChatGPT 订阅 · 直连」通过 Codex 原生目录选择模型，在所选项目启动独立终端。也可在「账号与额度」展开订阅模型。直连不计入网关用量，不修改桌面端配置。任一窗口剩余不超过 10% 时提示手动切换，超过 15 分钟或到达重置时间请刷新。不会自动使用其他供应商或重置卡。
- 本地文件格式可能随版本变化。项目费用为已计价请求的小计，缺失价格或用量的请求不能视作免费。诊断提示只用于排查，不会自动切换模型或中止任务。

用 `go test -race ./cmd/seikogw -run 'TestDesktop(Flow|Product)'` 在临时库中验证供应商、凭证开关、模型查询、鉴权、热刷新和用量汇总。


| 客户端入口 | 当前上游要求 |
| --- | --- |
| `POST /v1/chat/completions` | OpenAI 兼容 Chat，支持 JSON 和 SSE |
| `POST /v1/messages` | Anthropic 官方与 TokenLink 默认原生转发，其他线路转换为 Chat |
| `POST /v1/responses` | 优先原生，copilotTencent 或 ChatOnly 目标转换成 Chat |

```mermaid
flowchart LR
    A["兼容客户端"] --> B["本机鉴权与协议适配"]
    B --> C["按模型和场景选择上游"]
    C --> D["使用个人凭证请求模型"]
    D -->|成功| E["JSON 或 SSE 回传"]
    D -->|输出前可重试的错误| C
    E --> A
    E -.-> F["进程内统计、日志和费用估算"]
```

## 协议选择和模型测试

单供应商模式可在启动前勾选「仅用 Chat」，CLI 策略可在目标设置 `"ChatOnly":true`。原生 Responses 或 Messages 返回 405 或 501 时，若无金额预算且目标不是 Anthropic 官方地址，网关可向同一目标改用 Chat 一次。404、鉴权失败、限流或已开始输出均不触发协议降级。

转换要求自包含文本历史，支持函数调用和工具结果。无法通过 previous_response_id 还原服务端历史。网页搜索、命名空间和自定义工具等可选声明可能省略，数量见请求详情。工具参数缓冲到结束后校验。不要将转换线路视为完整的原生协议实现。

模型库的能力测试会产生真实请求，点击一次只测试一个选项，使用第一把启用的密钥。探测直接访问供应商，不计入任务预算。Chat Tools 只检查模型是否生成 ping 调用，不执行命令。

## 产品要解决的三个问题

[产品设计与交互](docs/PRODUCT.md)

1. **能用吗？** 通过桌面端与 CLI 管理供应商、模型和单把 Key。接入应用时预览、备份、可还原。体检会区分普通聊天成功和工具调用、多轮交互通过。
2. **为什么这么贵？** 重点建设任务级追踪，把请求、重试、工具返回和缓存用量放在同一条时间线上。区分上游报告、本地估算和缺失数据。默认不保存正文。
3. **为什么选它？** 现有网关支持权重、冷却和故障切换。后续会按模型能力和预算筛选并解释每个选择。目标设计默认禁止跨供应商切换。当前只应把可接收同一请求的可信上游放在同一候选组。

## 快速开始

CLI 模式运行 Go 本地 HTTP 服务，默认监听 `127.0.0.1:8080`。可用环境变量配置路由，也可以通过命令行管理 SQLite 中的供应商、开关、密钥和凭证引用。

需要 Go 1.26。先用本地模拟上游跑通请求和 SQLite 升级，无需配置真实 Key。

```bash
go test -count=1 ./...
```

如要调用真实上游，在新终端中准备好 OPENAI_API_KEY，以下请求可能产生费用。

```bash
make build
SEIKOGW_UPSTREAM_URL=https://api.openai.com \
  SEIKOGW_UPSTREAM_KEY="$OPENAI_API_KEY" \
  SEIKOGW_KEY=local-gateway-key ./bin/seikogw
```

网关启动后，在另一个终端执行以下命令。把 `<模型ID>` 换成上游支持的模型。`curl -N` 会关闭 curl 的输出缓冲，便于看到事件陆续到达。

```bash
curl http://127.0.0.1:8080/healthz
curl -N http://127.0.0.1:8080/v1/chat/completions \
  -H 'Authorization: Bearer local-gateway-key' \
  -H 'Content-Type: application/json' \
  -d '{"model":"<模型ID>","messages":[{"role":"user","content":"你好"}],"stream":true}'
```

## 按名称引用服务商

以下示例假设本机已有 OPENAI_API_KEY 和 SEIKOGW_KEY。前者用于上游，后者只提供给本地客户端。请把模型名换成账号实际支持的模型。

```sh
export SEIKOGW_PROVIDER_PERSONAL="${OPENAI_API_KEY:?请先设置 OPENAI_API_KEY}"
export SEIKOGW_KEY="${SEIKOGW_KEY:?请先设置本地访问密码}"
export SEIKOGW_POLICY='{
  "Providers": [
    {"Name":"personal","URL":"https://api.openai.com/v1","KeyEnv":"SEIKOGW_PROVIDER_PERSONAL"}
  ],
  "Targets": [
    {"Provider":"personal","Model":"gpt-4o"},
    {"Provider":"personal","Model":"gpt-4o-mini"}
  ]
}'
go run ./cmd/seikogw
```

Provider 保存连接信息，Target 决定哪些模型可以走这条连接。只支持 OpenAI 兼容上游，模型名按原样传递。KeyEnv 必须以 SEIKOGW_PROVIDER_ 开头，后缀只用大写字母、数字或下划线。免密本地服务可省略 KeyEnv。引用 Provider 的路由不能再填写 URL 或 Key。重启后配置生效，换用下方单上游示例前先执行 `unset SEIKOGW_POLICY`。

当前同一服务商下的不同路由分别维护冷却和失败次数。旧版直接在 Target 中填写 URL 和 Key 的配置仍然可用。

## 命令行

`go run ./cmd/seikogw --help` 查看帮助，`go run ./cmd/seikogw version` 查看版本。两者都不会打开数据库。加上 `start` 或省略子命令均会启动网关。

## 从 SQLite 加载服务商

启动时自动创建用户配置目录下的 SeikoGW/seikogw.db。macOS 默认路径为 `~/Library/Application Support/SeikoGW/seikogw.db`，也可用 `SEIKOGW_DB_PATH` 指定文件。启动需要能打开该数据库，即使只使用旧版环境变量配置。

首次升级旧库前建议备份。v4 支持用稳定 ID 引用服务商，例如 `{"Targets":[{"ProviderID":1,"Model":"demo"}]}`。请用实际 ID 替换 1。按名称引用时，改名后仍须同步修改策略。

每把开启的 Key 产生一个独立候选，继承路由权重。无凭证记录允许免密访问。全部停用时该服务商没有候选，显式策略不会回退到默认上游。更改后可刷新上游池。

本地密钥绑定原始 URL，更改地址后需要重新绑定。

假设数据库中已保存名为 personal 的服务商，且已设置该记录 KeyEnv 指向的环境变量，就可以省略上面示例中的 Providers 数组，只保留模型路由。

```sh
export SEIKOGW_POLICY='{"Targets":[{"Provider":"personal","Model":"gpt-4o"}]}'
go run ./cmd/seikogw
```

- 只有 Targets 引用的数据库记录才会参与选路。未配置策略时沿用 SEIKOGW_UPSTREAM_URL 和 SEIKOGW_UPSTREAM_KEY。
- 被引用的名称在环境配置和数据库中重复定义、找不到服务商或缺少所需密钥时，启动会报错。环境配置不会自动写入数据库。
- macOS / Linux 可对启动日志中的网关 PID 执行 `kill -HUP <PID>`，重读 SQLite。失败时保留旧配置（旧 Key 仍可能被使用），请检查日志。已选路请求沿用旧池，新池重置冷却和轮询分数，额度与指标保留。修改外部环境变量仍需重启。
- 执行 `go test -v -count=1 ./cmd/seikogw -run TestStartupWithSQLite` 可用临时数据库和模拟上游验证整个加载过程。

## 验证流式交付与断连取消

```bash
go test -v ./internal/server -run 'TestChatProxy'
```

测试通过本地 HTTP 连接运行网关和模拟上游。首段测试等客户端读到完整 SSE 事件后才允许上游发送余下内容。断连测试在读到首段后关闭客户端的响应体，并等模拟上游的请求上下文收到取消信号。

## 环境变量

| 变量 | 说明 | 默认值 |
| --- | --- | --- |
| `SEIKOGW_DB_PATH` | SQLite 文件路径 | 用户配置目录下的 SeikoGW/seikogw.db |
| `SEIKOGW_POLICY` | 供应商、目标、限流与超时策略 JSON | 空 |
| `SEIKOGW_LISTEN` | 监听地址 | `127.0.0.1:8080` |
| `SEIKOGW_KEY` | 客户端访问网关的 Key | 空 |
| `SEIKOGW_UPSTREAM_URL` | 上游 Base URL，支持有无 `/v1` 后缀 | 空 |
| `SEIKOGW_UPSTREAM_KEY` | 上游 API Key | 空 |

## 跟着一次请求读代码

1. 从 [server.go](internal/server/server.go) 的 New 开始。三个 POST 入口共用一个 gateway，所以同一客户端换接口也会消耗同一份额度。
2. 打开 [chat.go](internal/server/chat.go) 的 handle。先验身份，解析请求，再扣一次额度。进入 for 循环后，即使上游返回 429，切换到备用 Key 也不会重复扣减。无匹配渠道或最终失败也消耗这次额度。
3. 查看 [auth.go](internal/server/auth.go) 的 check。Quota 限制总次数，RPS 限制长期速率，Burst 允许短时突发。例如 RPS 为 2、Burst 为 4 时，满桶能立即发 4 次，之后每半秒恢复一次。
4. 查看 [pool.go](internal/server/pool.go) 的 pick 和 finish。先匹配 model 和客户端提供的 X-Seiko-Scene，再选数字最小的优先级组。组内按权重轮询。场景头只做路由，不能作为权限证明。429 优先采用 Retry-After，默认冷却 30 秒。连续三次服务端失败后暂停 30 秒，到期用下一次请求探测恢复。
5. 查看 [messages.go](internal/protocol/messages.go) 和 [stream.go](internal/protocol/stream.go)。Messages 的 system 被放进 Chat 消息列表首位。流式返回时，Push 逐段发送内容，End 在上游正常结束后补发用量和结束事件。当前支持常见文本和工具块，暂不覆盖图片、思考块等扩展。Responses 转换见 internal/protocol/responses.go。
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

### 管理供应商

通过 `seikogw provider add home https://example.org SEIKOGW_PROVIDER_HOME` 保存环境变量名，免密服务可省略最后一个参数。用 `provider list` 获取编号，再使用 `provider rename 1 local`、`provider disable 1` 或 `provider enable 1`。下文示例中的 seikogw 可替换为 `go run ./cmd/seikogw`。

### 管理凭证

`key add-env 1 work SEIKOGW_PROVIDER_WORK` 只保存变量名。可将密码管理器的单行输出通过管道传给 `seikogw key add-stdin 1 backup`，以明文存入本机 SQLite，避免在命令参数中输入真实 Key。用 `key list 1` 查编号，`key disable 1 2` 和 `key enable 1 2` 操作供应商 1 的凭证 2。不要把密钥写进备注。

### 发现模型

`seikogw models 1` 使用第一把启用的凭证请求该供应商的 GET /v1/models，输出排序去重的模型 ID，不修改策略。无凭证记录时免密查询，全部停用则拒绝查询。列表不能证明 Responses 或工具调用兼容。

### 用 Codex 验证本地链路

安装 Codex CLI 后运行 `SEIKOGW_TEST_CODEX=1 go test -v -count=1 ./cmd/seikogw -run '^TestCodexCLI$'`。测试创建临时 HOME、CODEX_HOME 和 SQLite，使用两套假凭证。真实 Codex CLI 向本地网关发起 Responses 请求，由模拟上游返回 SSE 文本 SEIKO_OK 与示例用量。无需配置个人账号，测试结束清理临时配置。该检查只覆盖文本流，尚未验证真实厂商与工具调用。

### 本地开发版的统一路由与恢复

在「路由」选择两个或更多账号模型，创建组后在「客户端接入」选择 `group/组名`。组内请求可能发送到任一选中的上游。付费 API 需要单独勾选，允许后即使订阅只是临时故障也可能产生费用。通过「用量分析 → 路由」检查重试和估算费用。

「设置 → 本机备份与诊断」可保存当前数据库旁的版本化目录设置文件。恢复前请断开已绑定客户端并停止网关，预览并核对付费组数量。只恢复同一数据库的组、单价和隐藏项。供应商密钥、订阅授权、历史和客户端原始配置均不在此备份中。详见[规划与验收](docs/ROADMAP.md)。
