# SeikoGW 产品路线图

[产品设计](PRODUCT.md) · [技术流程](ARCHITECTURE.md) · [运行网关](../README.md)

## 现阶段目标 · 面向个人开发者的 AI 资源管理、可观测性与工程评测平台

### 当前开发版 · AI 开发项目周报与主动洞察

[查看周报](ACTIVITY.md#项目周报) · [数据与刷新](ARCHITECTURE.md#项目周报) · [示例](screenshots/project-weekly.png)

| 编号 | 提交 | 能力 |
| --- | --- | --- |
| 361 | 8b69604 | 完整自然周与相邻七日区间 |
| 362 | 9852b73 | 同一批记录按项目与星期对照 |
| 363 | 55eeb45 | 区分明确失败、请求增多和均值变化 |
| 364 | fee6abc | 跨项目选择优先提示，保留其他依据 |
| 365 | 6cb7645 | 桌面周报、概览摘要和集成验证 |
| 366 | d7078b2 | 周报界面、历史周和同日图表 |
| 367 | 3167a1c | 核对失败请求，返回原周报位置 |
| 368 | dccb4a2 | 脱敏预览、复制 Markdown 与 Agent 提问 |
| 369 | f9ef560 | 概览主动提醒和按周关闭 |
| 370 | [提交历史](https://github.com/yyy144250/seikogw/commits/main/docs/screenshots/project-weekly.png) | 跨周刷新、小数精度和桌面验收 |

### 当前开发版 · AI 开发项目健康分析

[从项目找到请求](ACTIVITY.md#项目健康分析) · [统计范围](ARCHITECTURE.md#项目健康分析) · [示例](screenshots/project-health.png)

| 编号 | 提交 | 能力 |
| --- | --- | --- |
| 351 | c3ed8da | 相邻周期、计量覆盖与用量变化拆分 |
| 352 | 63a8d44 | 按项目编号汇总，单列未归属请求 |
| 353 | 9cf5ab1 | 从同一批记录查看趋势、模型与用途 |
| 354 | 3580e5f | 仅在项目和时间范围内追溯上下文线索 |
| 355 | 2ed206a | 针对已跟踪的会话跨日复查 |
| 356 | 53ff646 | 桌面查询接口及临时数据库集成验证 |
| 357 | 44108f1 | 项目健康列表、时间切换、搜索与排序 |
| 358 | b689628 | 拆分变化并定位原始请求 |
| 359 | 6e9085c | 从项目展开上下文证据与后续变化 |
| 360 | 4744732 | 概览入口、合并同类提示和桌面验收 |

### 当前开发版 · 上下文优化助手

[试一次调整](ACTIVITY.md#上下文优化助手) · [数据范围](ARCHITECTURE.md#上下文优化助手) · [界面](screenshots/context-coach.png)

| 编号 | 提交 | 能力 |
| --- | --- | --- |
| 341 | d339229 | 识别突然增长，区分持续、回落和证据不足 |
| 342 | 72a8088 | 依据重复携带、增长和组成给出优先顺序 |
| 343 | 16af439 | 保存单项复查目标，兼容旧版标记 |
| 344 | 690247b | 生成原对话指令和新会话交接提示 |
| 345 | 47efa08 | 从会话建议打开原始样本和增长时间线 |
| 346 | 8c366f9 | 按标记目标比较每次请求的平均体积 |
| 347 | e4eb4f6 | 从日报中筛选有建议的会话 |
| 348 | 0e33b99 | 概览按需核对已标记会话 |
| 349 | 5ee29db | 只读 MCP 提供趋势、证据缺口及操作建议 |
| 350 | a1fa5b5 | 手动切换目标、跨日复查回归和桌面验收 |

### 当前开发版 · 上下文增长时间线

[使用指南](ACTIVITY.md#定位上下文增长) · [查询和证据](ARCHITECTURE.md#增长时间线) · [示例](screenshots/context-growth.png)

| 编号 | 提交 | 能力 |
| --- | --- | --- |
| 331 | aed6f1a | 相邻入口体积变化和缺测、重叠判断 |
| 332 | 4492132 | 追踪首次出现的工具结果与后续携带 |
| 333 | b5f16c0 | 按快照分页及跨页比较 |
| 334 | 314c9e2 | 桌面查询和快照校验 |
| 335 | 4d1a2b9 | 入口 JSON 和上游输入双视图 |
| 336 | 842441d | 相邻请求明细与原样本跳转 |
| 337 | 9e5208b | 按需追踪工具结果并打开后续样本 |
| 338 | 2c61020 | 日报直达和跨午夜重叠保护 |
| 339 | e2e07fb | MCP 相邻请求变化摘要 |
| 340 | 6cfb473 | 原生请求回归、桌面体验和操作指南 |

### 当前开发版 · 会话上下文分析

[从日报到请求样本](ACTIVITY.md#上下文哪些部分可以精简) · [结构统计](ARCHITECTURE.md#上下文结构和重复携带) · [只读查询](MCP.md)

| 编号 | 提交 | 能力 |
| --- | --- | --- |
| 321 | 0141cd4 | 识别原生命令和补丁结果，校验分类版本与字节分项 |
| 322 | 81da5de | 累计体积、覆盖情况、单次峰值和最近有效样本 |
| 323 | e48e87a | 重复携带的工具结果排行与本机样本链接 |
| 324 | ef6fab9 | 日报和完整会话各自的上下文统计 |
| 325 | 0ad1d81 | 会话上下文分布和工具结果核对 |
| 326 | fdc0750 | 日报前五会话的结构摘要与复盘入口 |
| 327 | da5f426 | 持续偏大部分的试验建议 |
| 328 | 07857d4 | 调整前后分项均值、分类升级和缺失提示 |
| 329 | ab729ab | 只读 MCP 的当日与跨天上下文统计 |
| 330 | fad5ff6 | 单次请求入口与适配后对照、原生订阅和桌面复查回归验证 |

### 当前开发版 · 会话成本优化

[使用方法与指标范围](ACTIVITY.md#调整后用量变了吗) · [本机数据流](ARCHITECTURE.md#从会话证据到调整前后复查)

| 编号 | 提交 | 能力 |
| --- | --- | --- |
| 311 | d0d56ac | 核对相邻请求条件，排除并行和配置变化 |
| 312 | d7ff336 | 从重复工具结果、输入增长和缓存下降中选择一条建议 |
| 313 | 4d63d12 | 日报按当日范围查找前五会话的优化线索 |
| 314 | 6c38dcf | 按固定起点对比调整前后的普通请求 |
| 315 | 820d2cc | 本机持久化标记与并发写入检查 |
| 316 | a40b22c | 日报和会话证据、固定提示复制 |
| 317 | 7f10a0e | 复查面板、样本链接和排除原因 |
| 318 | 178f4df | 概览返回已标记会话 |
| 319 | 78e77b0 | 本机只读 MCP 分享限定范围的建议 |
| 320 | 4429292 | 原生订阅和桌面复查验收、多会话选择与刷新 |

### 当前开发版 · 本机只读 MCP

| 编号 | 提交 | 能力 |
| --- | --- | --- |
| 301 | da7277f | 今日出口用量与可选金额 |
| 302 | bd0f8e3 | 今日会话榜与跨天复盘 |
| 303 | ef68521 | 近期失败样本和原会话进展 |
| 304 | 8135f09 | stdio 工具发现、参数校验与结构化结果 |
| 305 | e05c652 | 同一系统用户的本机通道与授权撤销 |
| 306 | 8dc9054 | 桌面包和 CLI 入口与客户端配置 |
| 307 | 7111026 | 设置页授权和配置复制 |
| 308 | ee7272a | 日报、AI 分析入口和实际调用状态 |
| 309 | c3acdd3 | 真实子进程、撤销与隐私回归 |
| 310 | de61933 | 多面板授权同步与[接入指南](MCP.md) |

### 当前开发版 · 原会话进展与今日消耗

| 编号 | 提交 | 能力 |
| --- | --- | --- |
| 285 | 5137879 | 工具提出与首次回传证据 |
| 286 | 1e750e0 | 区分普通、辅助、用途未知与重叠调用 |
| 287 | df10855 | 固定快照的跨页会话回查 |
| 288 | e932316 | 只读进展查询和桌面摘要 |
| 289 | 0bc0af1 | 从原请求核对后续进展 |
| 290 | 1c4563a | 会话内回查工具交接的两端 |
| 291 | 5508dae | 可选关联分析区分会话和线路 |
| 292 | db1b5b6 | [进展核对与跨页回归](ACTIVITY.md#502-后原对话还在继续吗) |
| 293 | 967c15c | 按结果和用途互斥归集消耗 |
| 294 | 5023629 | 工具结果重复携带体积与样本 |
| 295 | 60d86c6 | 可比请求的输入和缓存变化依据 |
| 296 | b37c52c | 从消耗去向回查用量与费用峰值 |
| 297 | a41adf1 | 本机当日完整快照与独立排名 |
| 298 | 7a693df | 从概览打开日报和明细 |
| 299 | 5520c5e | 日报脱敏预览与样本、金额选项 |
| 300 | [提交历史](https://github.com/yyy144250/seikogw/commits/main/cmd/seikogw/trace_cost_journey_test.go) | [跨流程核对与使用指南](ACTIVITY.md#今天的消耗从哪里来) |

### 当前开发版 · 精简导航和本地扩展

| 编号 | 提交 | 能力 |
| --- | --- | --- |
| 269 | 1f46e69 | 九项常用导航与原页面跳转 |
| 270 | fa2083e | 更多功能、固定与恢复默认 |
| 271 | 12aa96f | 键盘命令与最近访问 |
| 272 | 29a9d32 | 小窗口布局和弹层样式 |
| 273 | 0ff1648 | 本地清单与静态资源检查 |
| 274 | 076c925 | 登记、重载与启动恢复 |
| 275 | 0d2d47e | 扩展目录预览和管理 |
| 276 | 3e1c1e6 | 逐项授权与实例撤销 |
| 277 | d15e9ce | 独立 WebKit 页面与命令入口 |
| 278 | 8db4432 | 受限消息与取消查询 |
| 279 | 3ea1bff | TypeScript 扩展 SDK |
| 280 | 86090b5 | 出口用量与金额授权 |
| 281 | 4672390 | 独立 React 用量示例 |
| 282 | af99cc8 | 重载确认与 macOS 端到端回归 |
| 283 | 907808f | 脱敏工单预览与复制 |
| 284 | [提交历史](https://github.com/yyy144250/seikogw/commits/main/docs/EXTENSIONS.md) | [扩展开发、授权边界与本机验收](EXTENSIONS.md) |

下一步先验证更多本地只读场景和兼容性。暂缓插件市场、线上分发和通用脚本权限。

### 当前开发版 · 会话消耗、线路复核与分析

| 编号 | 提交 | 能力 |
| --- | --- | --- |
| 253 | 1e9d6d3 | 完整会话快照与计量覆盖 |
| 254 | 6f76ab2 | 按用途、目标和结果查看消耗与明细 |
| 255 | fc92f43 | 记录时价格拆分与缓存读取 |
| 256 | 0346ea8 | 从用量变化定位原请求 |
| 257 | 8544169 | 已确认完成样本与跨页计量核对 |
| 258 | a7668a6 | 相邻两期线路入口条件匹配 |
| 259 | d20b5d7 | 区分流量构成与同组完成率变化 |
| 260 | 85ac77e | 诊断线索、协议证据与后续调用 |
| 261 | 10f77a1 | 请求、会话和线路共用脱敏摘要 |
| 262 | 98bca9f | 复制给 Agent 或复制 JSON |
| 263 | 15d3d2d | 按需附金额、筛选样本 |
| 264 | fb0ab6f | 明确选择 API 账号和模型 |
| 265 | d346488 | 确认后单次分析、取消与计量 |
| 266 | 2f13469 | 纯文本解释与本次证据回查 |
| 267 | 6295fac | 窄窗口分析面板和回环集成验证 |
| 268 | 80e3d95 | [操作、边界与本机验证](ACTIVITY.md#把证据交给-agent) |

### 当前开发版 · 从一次请求到会话和环境核对

| 编号 | 提交 | 能力 |
| --- | --- | --- |
| 237 | fca5761 | Codex 请求用途与依据 |
| 238 | f2d9514 | 正在进行的请求与刚结束的调用 |
| 239 | 1703160 | 按请求用途筛选和下钻 |
| 240 | 00083f5 | 连续失败提示 |
| 241 | d89bb49 | 跨页会话索引与作用域隔离 |
| 242 | 96e5eb8 | 可搜索和命名的会话列表 |
| 243 | f511655 | 会话时间线和工具交接 |
| 244 | 1918626 | 用量复盘与历史项目关联 |
| 245 | 10d34ad | 本机请求基线 |
| 246 | a2cde5c | 环境差异核对 |
| 247 | 71da130 | 双时段性能与计量 |
| 248 | 6347667 | 复核后续调用和脱敏摘要 |
| 249 | 5ab0be2 | macOS 菜单栏用量和快捷入口 |
| 250 | 9e7c606 | 应用内提醒及静默设置 |
| 251 | 7369ead | 会话与回退统计校准、跨页定位和对照表头 |
| 252 | 397705b | [日常操作与跨页回归](ACTIVITY.md) |

### 当前开发版 · 工作台与日常诊断

| 编号 | 提交 | 能力 |
| --- | --- | --- |
| 165 | 55e2480 | 可选长期共享，正常退出后恢复模型与统计授权和已用次数 |
| 166 | 5a33d36 | 记住连接时持久化每日摘要，按天检查变化，同一出口去重 |
| 167 | d6b4953 | 后台刷新当天数据，跨设备视图按发起端或出口查看 |
| 168 | 25af563 | 区分缓存未报告、读取为零和写入量 |
| 169 | 3fe0232 | 统一计量字段，分开统计本地日志与网关，按日比较费用 |
| 170 | d04c575 | 比较数量与单次均价影响，显示计价覆盖率 |
| 171 | a8c6bc9 | 统计协议适配前后的请求结构 |
| 172 | f2b5b59 | 对比同会话前序请求，按组成展示变化 |
| 173 | 6cb1845 | 检查成功响应中的模型标识、用量自洽性和相近请求的输入密度变化 |
| 174 | 1ffc3c5 | 汇总已授权远端模型，显示线路状态与检查耗时 |
| 175 | 8d3a696 | macOS 可选 Bonjour 发现，配对前核对邀请与发现编号 |
| 176 | 5771aec | 在异常列表与请求详情保留有矛盾的数字证据 |
| 177 | 35cf990 | 分供应商与模型统计缓存读取差价，排除矛盾计数 |
| 178 | ecfc6f4 | 读取完整时间窗口，按供应商和目标模型汇总两期网关健康数据 |
| 179 | 0dded85 | 同模型跨供应商比较，显示有效样本与近期异常 |
| 180 | 6325faa | 手动执行合成订单提取、上下文检索和工具参数评测 |
| 181 | 14cec14 | 将本机最近 500 次质量抽查摘要关联到健康报告 |
| 182 | 0deb4ad | 顶栏齿轮与分类设置，侧栏直达供应商健康 |
| 183 | eed528a | 在本机对照纯文本输入的分词参考值与上游上报量 |
| 184 | fe1f307 | 选择同模型的多家 API 供应商，逐家对照并可停止后续请求 |
| 185 | bbc1239 | 按两期样本提示成功率、首段耗时和同题通过率变化 |
| 186 | 72b8f6a | 支持 1,000、4,000 和 16,000 条合成记录的分档检索抽查 |
| 187 | e79a3c2 | 订阅模型目录遇到 401 时最多续期一次，按来源提示同步失败原因并保护缓存 |

### 当前开发版 · 请求诊断与独立工具

[运行五个命令](../README.md#独立工具开发版) · [工具依赖与拆分条件](EXTENSIBILITY.md#独立工具的边界)

| 编号 | 提交 | 能力 |
| --- | --- | --- |
| 188 | 91177c7 | Responses 转 Chat 时保留显式推理档位，覆盖原生请求、401 与 405/501 回退 |
| 189 | 57061a1 | 在请求详情按尝试展示协议、HTTP 状态与出站档位，区分未观测与已上报的零值 |
| 190 | e17e74c | SeikoDoctor 用进程内模拟上游检查网关协议、工具调用与流式结束 |
| 191 | 3942e4e | SeikoBench 对比两份 Go 验收报告，用同一组测试复验历史 502 故障 |
| 192 | 62d28a3 | SeikoGuard 对比两份请求的指令和工具定义字节数，可设置增长上限 |
| 193 | f228b43 | SeikoCost 按 UTC 日期和出口去重，核对本机与其他设备的摘要和已计价小计 |
| 194 | 6e66b46 | SeikoTrace 从桌面复制最小路径摘要，离线定位首次档位变化，统一构建五个命令 |

### 当前开发版 · SeikoBench 离线工程验收

| 编号 | 提交 | 能力 |
| --- | --- | --- |
| 195 | 81ba7be | 版本化任务描述、修改范围、独立验收规则和兼容的断言清单 |
| 196 | 015bac8 | 从固定提交导出不含 Git 历史的源码副本，独立应用并核对补丁 |
| 197 | 3b983c8 | 注入验收测试，区分断言失败、环境不可用、超时、取消及证据不全 |
| 198 | 1410978 | 记录实验条件与文件摘要，检查可比性，再计算逐项变化 |
| 199 | 09b1664 | CLI 支持快照导出、补丁对照、单次 JSON 报告与离线复核 |
| 200 | ec20b90 | 用第二道真实题验证显式推理档位传递，识别写死 high 的实现 |

[两道题的运行说明](../benchmarks/README.md) · [运行边界](ARCHITECTURE.md#seikobench-离线验收)

502 题的部分修复通过 1/10，完整修复通过 10/10。推理题的原始实现、固定 high 和正确修复分别通过 5/14、4/14 和 14/14。这是两道题的行为断言，未测量模型质量、生成耗时或费用。

### 当前开发版 · SeikoBench 推理档位实验

| 编号 | 提交 | 能力 |
| --- | --- | --- |
| 201 | 4427686 | 对照内置任务、源码和断言全集检查验收记录，区分缺失值与零 |
| 202 | c2f6947 | 有版本的配对计划、交错顺序、请求与并发上限 |
| 203 | ef53a0e | 独立轮次、模拟生成、补丁审阅边界与取消清理 |
| 204 | 29b585e | 临时只读 Codex CLI、本机模拟上游和补丁采集 |
| 205 | 0b570c9 | 每轮独立计量，核对入口、出站、接收端与协议回退 |
| 206 | 5e2b382 | CLI 实验管理、合成差异、重复验收和文本与 JSON 复核 |

[实验指南](../benchmarks/experiments/README.md) · 固定补丁 12 轮通过，真实 CLI 对接模拟上游 4 轮通过，合成差异 8 轮中 4 轮按预期失败。下一阶段优先考虑待审补丁的本地保管和授权、隔离执行与真实用量证据，再评估付费试验。当前结果不能支持模型推荐。

### 当前开发版 · 桌面工程评测

| 编号 | 提交 | 能力 |
| --- | --- | --- |
| 207 | f0068db | 生成与验收关联，独立核对工程和请求证据 |
| 208 | a46b084 | 工作台、项目、资源、记录四组导航与内置行为对照 |
| 209 | 1ad4dee | 本地只读导入、重新汇总与逐轮详情 |
| 210 | f61f210 | 检查项差异、内置补丁与逐次请求证据 |
| 211 | c90bf22 | 任务库、计划预览与可信工程环境检查 |
| 212 | 3b3c3c5 | 后台执行、取消、历史恢复和导出 |
| 213 | 8941623 | 筛选后汇总和稳定分页 |
| 214 | 3fd27e3 | 工作台概览、首次使用与今日计量 |
| 215 | fdf3397 | 专属入口归属与客户端历史 |
| 216 | ed52cb8 | 统一请求详情与逐次协议证据 |
| 217 | 5c74062 | 按任务 ID 复盘活动和已结束入口 |
| 218 | 19f979a | [异常建议、后续成功证据与日常操作](ACTIVITY.md) |
| 219 | b12e65d | 记录协议结束事件，Doctor 检查原生 Responses |
| 220 | 6aefa32 | 区分请求失败、取消、未确认和成功 |
| 221 | daa2d61 | 按启动器配置版本区分新旧入口 |
| 222 | 2b13067 | 概览和接入行直达本版最近结束的请求 |
| 223 | 143434f | 从原请求跨页核对七天内的后续调用 |
| 224 | [提交历史](https://github.com/yyy144250/seikogw/commits/main/cmd/seikogw/verification_test.go) | 切换入口、中断与恢复的本机回归，概览直达未确认记录 |
| 225 | dc36b0e | 区分协议结束、输出受限、拒答与工具交接 |
| 226 | ada312d | 请求诊断、异常归组与后续调用证据 |
| 227 | 6e04b28 | 流结束原因工程题与本机复验 |
| 228 | 51947eb | 从专属终端或任务绑定本机项目 |
| 229 | e5518e7 | 按项目分析模型、会话与请求 |
| 230 | cb4f3a7 | 解释两个周期之间已计价费用的变化 |
| 231 | 4384904 | 自然使用的配置对比与抽样 |
| 232 | 4cdf616 | 今日工作台和按时段查看调用 |
| 233 | 5d262e6 | 供应商、账号、模型质量趋势 |
| 234 | 142d5db | 设备资源和授权管理，回环验证 |
| 235 | 99efceb | 返回、筛选、弹层与按需加载 |
| 236 | [提交历史](https://github.com/yyy144250/seikogw/commits/main/internal/store/workspace_benchmark_test.go) | [工作台查询基准](ARCHITECTURE.md)、同名仓库与异常复查验收 |

下一步用日常调用验证从原记录定位下一步是否能控制在两分钟内。保留模拟与实际使用的区别，优先检查其他客户端的配置归属是否可靠。工程评测保留为可选工具，模拟实验不提供选模建议。

下一步用两台 Mac 验收 Bonjour 发现、正常重启、离线补齐、重复连接与撤销。继续评估本地模型接入、用量异常复核和真实上游评测的一致性。跨设备当前只同步用量摘要，费用拆分与请求结构对比仍在本机执行。

## 第 137 课之后的交付顺序

保留已分配的编号，按以下顺序交付。开发、自动化验证和实机验收分开记录。

| 顺序 | 编号 | 工作与验收 |
| --- | --- | --- |
| 1 | 146–147 | 模型参考数据、单价与窗口更新，订阅趋势和账号迁移。验证不覆盖手动报价，不混用账号 |
| 2 | 148–151 | 多客户端并发、旧版升级与恢复、开源文档和 beta.3。核验安装包、版本及校验文件 |
| 3 | 138–145 | 持久配对、重连、跨日补报、双维度统计、多模型授权、路由组和订阅可行性、设备预算、双机验收 |
| 4 | 152–158 | 任务历史、跨机查看、项目授权、远程任务启停、结果、手机任务与通知 |
| 5 | 159–164 | 父子任务、独立工作区、并行执行、结果收集、Orca 与 T3 验证、端到端验收 |

### beta.3 发布检查

| 编号 | 已验证的内容 |
| --- | --- |
| 146 · `d439972` | 公开参考库 8 个来源均有有效条目。按官方地址和 ID 精确补缺，可选每日更新 |
| 147 · `febfd58` | 额度历史按周期分段，账号迁移预检。长期真实订阅数据待核对，腾讯目前仅企业额度查询 |
| 148 · `8ad8ae3` | 并发固定线路隔离测试及真实 Codex CLI 对本机模拟上游通过。其他客户端真实对话和工具回传待验收 |
| 149 · `dc66086` | 旧格式样例恢复、手动价格保留、错误价格拒绝、恢复前备份。未改动个人数据库 |
| 150 · `793c0ee` | 中英文说明、请求流向图、独立预算动图 |
| 151 · `1f48b0c` | 已发布 [v0.1.0-beta.3](https://github.com/yyy144250/seikogw/releases/tag/v0.1.0-beta.3)，在 Apple 芯片 Mac 上验证打包与本地签名 |

### 已有阶段目标
详见[多设备探索与竞品笔记](MULTI_DEVICE.md)。

| 顺序 | 目标 | 验收场景 |
| --- | --- | --- |
| 1 | 并行任务与独立预算 | 同一客户端同时跑两个任务，各自统计请求和费用。一个触限，另一个继续 |
| 2 | 设备配对与跨机用量 | 两台设备可只共享计量摘要。断网补报、重复同步后总量准确 |
| 3 | 跨机模型共享 | 笔记本可选工作站授权的模型，工具仍在笔记本执行，同一笔调用只计一次 |
| 4 | 任务中心与手机操作 | 执行端报告任务状态，手机可为指定任务追加预算，重复点击仅生效一次 |
| 5 | 多 Agent 协作 | 对同一版本并行测试和审查，结果归入同一父任务。验证 Orca 和 T3 Code 的接入方式 |

**首个里程碑**先在单机验证。任务 A 用完 20 次请求额度后，仅拦截 A 的后续请求。任务 B 继续运行。为 A 追加 5 次后，B 的预算和统计保持不变。无法可靠关联的请求单列，不能计入最近启动的任务。网关触限与 Agent 进程状态分别展示。

## 执行拆分

| 编号 | 交付内容 | 验收依据 |
| --- | --- | --- |
| 123 | 独立计量器与追加次数 | 并发互不阻塞，旧版本追加不能重复生效 |
| 124 | 统一网关按任务分配临时启动器 | 同一 CLI 多个入口，停用、热更新、撤销与未归属流量隔离 |
| 125 | 桌面任务中心 | 创建、打开终端、查看消耗、追加次数和结束入口 |
| 126 | 双实例离线验算 | 两份计量摘要合并，重复和乱序导入不重算 |
| 127 | 设备身份与配对 | 只读统计和调用模型可独立授权、撤销 |
| 128 | 跨设备用量同步 | 断线恢复、覆盖率、按设备筛选 |
| 129 | 远端目录与模型转发 | 单跳流式调用、取消、出口去重 |
| 130 | 执行端状态适配 | 区分网关触限、等待审批、任务退出与未知 |
| 131 | 手机待办与操作回执 | 限时授权、旧操作失效、离线不补发 |
| 132 | 多 Agent 交接原型 | 同一变更版本的测试和审查分别回报，验证 Orca 与 T3 接入边界 |

### 本地验证记录

| 编号 | 提交 | 验证入口 |
| --- | --- | --- |
| 123 | `03e33af` | TestIndependentRuns |
| 124 | `2ddab1c`、`7264e07` | TestParallelTaskRuns、TestConcurrentTaskSettlement |
| 125 | `1091ff8` | runBudget.test.mjs、任务中心 |
| 126 | `ff7b607`、`c64ce61` | TestOfflineDevices、TestOfflineReport、用量分析 → 跨设备用量核对 |
| 127 | `1f9d9e3`、`c9d8061` | TestPairing、TestDesktopPair，一次性只读统计邀请 |
| 128 | `053ef5a`、`d739684` | TestSyncUsage、TestUsageAcrossProcesses，设备共享 → 跨设备用量 |
| 129 | `1cca9fa` | TestRemoteModel，单个 API 模型的 Responses 流、撤销、转发去重 |
| 130 | `2442638` | TestMonitoredLauncher，两个模拟终端、审批标记、进程退出 |
| 131 | `ce41bef` | TestTaskCard，单任务限时链接、并发去重、过期和旧版本拒绝 |
| 132 | `adfb782` | TestHandoff，两个任务分别人工回报，校验工作区 HEAD |
| 133 | `abcb2f6` | TestRemoteModel，远端授权与网关状态检查，保护任务占用的连接 |
| 134 | `3a91763` | remoteTask.test.mjs，按授权编号关联远端模型、任务和设备 |
| 135 | `8fc61df` | TestDemoDeviceTask，无供应商双实例配对、任务流式响应、预算与撤销 |
| 136 | `c8db591` | 任务优先展示，区分受理上限、调用成功率和最近结果，精简模拟任务 |
| 137 | `c19e842` | 设备备注在连接、模型和统计中共用，仅本机当前共享连接有效 |

123–135 的上述场景已通过本机自动化验证。双进程各用独立临时数据库，经回环 TLS 连续同步，3 + 7 次请求合计 10 次，本机导出仍为 3 次。双机模拟任务截图确认已受理 3/3，真实模型转发、统计及新版桌面交互仍待双机验收。按选定 UTC 日期拉取，尚无后台历史补报。远端调用仅接受单个本机 API 模型授权。手机端需已有私有端口转发，尚未实测手机。Orca 工作树、T3 线程与 CLI 审批事件自动接入仍待实测，当前采用显式标记与手动交接。

## 已有能力与历史验收

本地开发版已完成统一模型目录、按客户端分发、订阅与 API 路由组、用量分析和目录备份。下表列出本轮变更，旧课程链接保留作历史索引。发布包以 GitHub Release 为准。

| 编号 | 功能 | 提交或验收入口 |
|---|---|---|
| 101 | WorkBuddy 实机目录验收 | `7f44a38` |
| 102 | 模型能力分类 | `119dbd1` |
| 103 | Codex 多模型 | `9de3f5e` |
| 104 | CodeBuddy IDE | `caf8d16` |
| 105 | CodeBuddy CLI 启动命令 | `049e17f` |
| 106 | 客户端状态核对 | `444f49e` |
| 107 | 授权额度采样 | `c4b332c` |
| 108 | 额度历史 | `9f20197` |
| 109 | 授权健康 | `46c9db3` |
| 110 | 跨账号路由 | `e3a704d` |
| 111 | 付费回退控制 | `4c8693f` |
| 112 | 统一路由组 | `3b36ea4` |
| 113 | 路由模板 | `903786d` |
| 114 | 请求选路过程 | `90725d4` |
| 115 | 冷却恢复 | `be8c52f` |
| 116 | 路由费用 | `127eb94` |
| 117 | 概览定位 | `8c801fc` |
| 118 | 多维归属 | `88a95d0` |
| 119 | 上下文排查 | `dc8e366` |
| 120 | 任务报告 | `189cf04` |
| 121 | 桌面布局 | `3725afb` |
| 122 | 目录备份与升级检查 | `TestCatalogUpgrade` |

1. 先验证客户端兼容性。在 WorkBuddy 已验证模型菜单切换及还原，待补真实对话和工具回传。Codex 与 CodeBuddy 仍需在真实客户端验收。
2. 再核对路由和账单。使用模拟限流对照请求详情与回退顺序，在支持额度响应头的账号上核对重置时间。未计价请求单独核查。
3. 发布前，用上一版数据副本演练升级和恢复，检查小窗口布局与多客户端并发。正式签名和公证留待后续。

## 已经可以验证的能力

- HTTP 网关支持 Chat 与 Responses 原生转发，Messages 文本、部分工具调用和 SSE 可转换到 Chat。Responses 可在受限模式下转 Chat。
- 当前按模型和场景筛选、按优先级和权重选择目标。支持 429 冷却、失败重试和被动恢复。已有的虚拟 Key 与请求额度是可选保护机制。
- 服务商可通过 Go 存储接口增删改查。启动时读取 SQLite，按环境策略绑定目标。SQLite 支持自动迁移，支持稳定 ID、多把凭证、独立开关、SQLite 本地明文密钥及环境变量引用。供应商和凭证变更支持 SIGHUP 刷新。
- 进程内指标和日志能看到请求数、重试、基础 Token 和费用估算。桌面端还支持持久化请求历史、手动任务归属、缓存单独计价和 Git 版本关联。

## 长期目标与验收条件

```mermaid
flowchart LR
    A["桌面网关与 CLI"] --> B["独立启动客户端"]
    B --> C["任务分析、费用模拟与预算"]
    C --> D["下一步：验证真实厂商和工具调用"]
    D --> E["协议扩展、路由解释与发布"]
```

| 阶段 | 用户要完成的事 | 可验证的交付条件 |
| --- | --- | --- |
| 1 · 个人网关 | 用自己的 Key 调用一个原生 Responses 模型 | 旧库升级后模型引用仍有效。可管理多把 Key，独立停用后新请求跳过它。API 密钥使用 SQLite 本地明文或环境变量引用。CLI 可列出模型、切换配置，并验证 Codex 调用与恢复 |
| 2 · 桌面与托盘 | 不打开终端也能接入应用 | macOS 优先。桌面与 CLI 共享网关，接入前预览并备份，断开时保护接入后用户自行修改的字段 |
| 3 · Token 分析 | 找出一项任务里成本最高的请求 | 用含工具调用、重试和缓存的固定样例对账，区分厂商报告、本地估算和未知项。默认无正文落盘 |
| 4 · 模型体检 | 选出适合编程工具的模型 | 分开验证 Chat、Responses、Messages 与流式工具回传。原生、转换、真实客户端验证分别标识。优先验证 Claude Code，单独记录 Cursor 各端限制 |
| 5 · 路由和预算 | 了解为什么换模型，避免超支 | 每次选择有可复核的排除理由。跨供应商默认关闭。并发预算预留与结算可测试，队列阻塞不影响强制预算判断 |
| 6 · 产品完善 | 在不同项目安全使用并升级 | 项目级策略可收紧权限，提供诊断、清理和备份恢复。公布测量环境、延迟与资源占用，验证安装和升级 |

## 近期课程

第 11 课已完成 [SQLite 版本管理与安全迁移](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=eoCkBybDpcWy&mode=wiki_mode)。第 12–42 课已实现以下功能。

| 课程 | 验证重点 |
| --- | --- |
| [12 · 供应商 ID](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=egiaFUKhaqwr&mode=wiki_mode) | `TestProviderIdentity` |
| [13 · 一对多密钥](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=eQmPlvTUyFeI&mode=wiki_mode) | `TestMultipleKeys` |
| [14 · 独立开关](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=ercrrtYRcNqO&mode=wiki_mode) | `TestProviderSwitches` |
| [15 · 系统凭证库](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=ebzNOdnfdOtb&mode=wiki_mode) | `TestKeychainKey` |
| [16 · Cobra 命令行](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=eddxhDGaAFqc&mode=wiki_mode) | `TestCLI` |
| [17 · 供应商命令](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=eedHwFahQMQJ&mode=wiki_mode) | `TestProviderCLI` |
| [18 · 凭证命令](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=ehpYUSttLvGT&mode=wiki_mode) | `TestKeyCLI` |
| [19 · 模型发现](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=eURITAfeCtbH&mode=wiki_mode) | `TestModelsCLI` |
| [20 · 刷新上游](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=efneHmuDVWHx&mode=wiki_mode) | `TestReloadRoutes` |
| [21 · Codex 接入](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=eqOTTlDbzslN&mode=wiki_mode) | `TestCodexCLI / TestResponsesTiming` |
| [22 · Wails 桌面端与本地网关](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=eHMGZRKVHcTZ&mode=wiki_mode) | `TestDesktopFlow` |
| [23 · 供应商编辑和连接测试](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=ebQQQaxHqahq&mode=wiki_mode) | 提交 `2fd1eb2` |
| [24 · 模型别名](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=emiHQSWcacMH&mode=wiki_mode) | 提交 `490fc66` |
| [25 · 加权路由和热更新](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=eTxPKApHtqrO&mode=wiki_mode) | 提交 `e9a47df` |
| [26 · Codex独立启动](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=eaLKwNmxxuCi&mode=wiki_mode) | 提交 `a120566` |
| [27 · Claude接入](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=euSDTkPcDLfy&mode=wiki_mode) | 提交 `c3b3ba2` |
| [28 · 菜单栏和登录启动](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=efLsNpWrhYlZ&mode=wiki_mode) | 提交 `e5df4af` |
| [29 · 请求追踪](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=eRnxuFmDMyzt&mode=wiki_mode) | 提交 `50e6529` |
| [30 · 异步存储](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=enEsNJZltZeZ&mode=wiki_mode) | 提交 `a4844d9` |
| [31 · Token计量](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=eozMNVZFDWwf&mode=wiki_mode) | 提交 `7382f8a` |
| [32 · 缓存计价](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=eVbPvmSdxTzq&mode=wiki_mode) | 提交 `03f36d1` |
| [33 · 用量报告](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=enDVxxQbWnAG&mode=wiki_mode) | 提交 `ae2cebc` |
| [34 · 会话归组](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=eXmPKQBnAUam&mode=wiki_mode) | 提交 `7aef7ec` |
| [35 · 任务归属](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=euiVaddcRLCI&mode=wiki_mode) | 提交 `3144faf` |
| [36 · 工具调用配对](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=eTjvriMnObfX&mode=wiki_mode) | 提交 `df06468` |
| [37 · 重复调用识别](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=eloDBGFbsroU&mode=wiki_mode) | 提交 `47be276` |
| [38 · 上下文增长](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=eStCWFwndsRY&mode=wiki_mode) | 提交 `5b157ad` |
| [39 · 异常提醒](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=eckUhsETXnxE&mode=wiki_mode) | 提交 `0350c5e` |
| [40 · 任务预算](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=eGCkgJjaJQJf&mode=wiki_mode) | 提交 `b48a790` |
| [41 · 成本模拟](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=ePmQAnOUysCA&mode=wiki_mode) | 提交 `6b55840` |
| [42 · Git版本关联](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=eUswAOXuAhZB&mode=wiki_mode) | 提交 `957d514` |
| [43 · 协议适配器](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=etKYtQpDIhlN&mode=wiki_mode) | 5fed7f5 |
| [44 · 文本转换](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=ewRkewcjJPJj&mode=wiki_mode) | 0581f1b |
| [45 · 流式事件](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=etXslkaVOLzT&mode=wiki_mode) | 710d977 |
| [46 · 并行工具](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=evoGCyNfuKBL&mode=wiki_mode) | 23690e5 |
| [47 · 多轮历史](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=eWtJFOnlWHWn&mode=wiki_mode) | 9fd8e0e |
| [48 · 原生Messages](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=eJEcAwdFUylJ&mode=wiki_mode) | cc17e83 |
| [49 · 能力测试](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=eMuITnLlGCbd&mode=wiki_mode) | 5fbebb2 |
| [50 · 受控降级](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=ejwXmHoupogR&mode=wiki_mode) | TestProtocolFallback |

第 21 课使用真实 Codex CLI 与模拟 Responses 上游验证文本流。真实厂商和工具调用仍需验证。第 42 课后可用 TestDesktopProduct 在本机模拟上游，验证模型映射、请求上限和计费。

初期不做团队账户、转售充值、扩展市场或独立聊天产品。后续迭代以真实任务中可复现的问题为依据。

## 桌面端迭代记录

| 课程 | 本地提交 | 验证入口 |
|---|---|---|
| 51 · API 账号与指定账号转发 | ec9161d | TestAccountPin |
| 52 · Codex 桌面配置接入和还原 | 63a1ffa | TestCodexAppLifecycle |
| 53 · 模型收藏、分类与隐藏 | 6c82146 | modelPrefs.test.mjs |
| 54 · 别名分组与主备线路 | b64a75d | TestRouteGroupEdit |
| 55 · 缓存差价与会话分析 | 3a08953 | sessionCosts.test.mjs |

### 多设备开发版验收（beta.3 之后）

| 编号 | 实现与边界 |
| --- | --- |
| 138 · `1c044bf` | 接收端按连接选择记住配对和备注。共享端仍须运行，授权最多 24 小时 |
| 139 · `7960007` | 联网后刷新状态、显示到期时间，不自动重发推理 |
| 140 · `c189ce3` | 补齐最近 7 个 UTC 日，最多缓存 8 天，退出后清空摘要 |
| 141 · `f95beeb` | 发起与出口双视图。发起设备以配对时提供的随机编号统计，不用于授权。旧数据无法追溯 |
| 142 · `b44ddfd` | 单次最多勾选 32 项本机 API 模型，共用授权，整体撤销 |
| 143 · `bead426` | 组名可展开为多个计费目标，暂不允许组、订阅及远端模型再次授权 |
| 144 · `c7b6771` | 共享端按授权限制总请求数，16 个并发请求在 3 次上限下仅放行 3 个。不同授权独立，未提供金额硬上限 |
| 145 · `2631c58` | 双进程自动化测试覆盖重开接收端后的统计去重。真实双机仍需以下验证 |

两台 Mac 使用同一开发包。先按 README 的模拟步骤配对，勾选「记住连接」并备注。只退出接收端，重新打开后核对设备名和有效期。再单独配对只读统计，对比同一天两个维度的合计，断网再恢复确认没有重复。若要验收真实模型，请先确认付费账号和费用范围，选两个 API 模型，设总上限 2，每个模型各调用一次，再检查授权用尽和撤销。不要发送密钥、邀请原文或真实提示词。

### 任务与协作开发版

以下改动已在主分支实现，未包含在 beta.3。操作见 [README](../README.md)。

| 编号 | 已验证的内容与边界 |
| --- | --- |
| 152 · `a136473` | 最近 100 个关闭入口的本地摘要，不保存启动凭证 |
| 153 · `b39ddb0` | 独立的只读任务授权，展示活动任务名、进程及计量 |
| 154 · `25c21bb` | 只授权一项有上限的 Codex 任务和本地仓库提交 |
| 155 · `86c77a4` | 固定只读审查的单次启动、停止及重复启动拒绝 |
| 156 · `ae40584` | 仅执行端展示最多 8 KiB 结果，不向对端传输原文 |
| 157 · `eee806f` | 手机额度卡增加状态和用量，仍需自备私有隧道 |
| 158 · `5fbb515` | 应用内待处理提示，审批依赖执行端上报和人工确认 |
| 159 · `e21eaf0` | 父任务验收依赖同一版本的两项人工回报，暂不支持任意依赖图 |
| 160 · `93e8a68` | 分离的 Git 工作区，脏工作区不自动清理 |
| 161 · `c6ef9d6` | 两个受限 Codex 并行检查，暂不自动写代码或合并 |
| 162 · `e3207c4` | 分开收集建议和依据，模型建议不能直接通过验收 |
| 163 · `c0f3204` | 外部终端保留目录及撤销测试通过，Orca 和 T3 Code [应用内待验收](MULTI_DEVICE.md) |
| 164 | TestCodexPair 在临时仓库启动两个真实 Codex CLI，通过本机模拟上游各调用一次，核验回报、验收及两个入口归档。没有验证真实模型判断质量 |

复验命令为 `SEIKO_ACCEPT_CODEX=1 go test -race ./cmd/seikogw -run '^TestCodexPair$' -count=1`，需要本机安装 Codex CLI。
