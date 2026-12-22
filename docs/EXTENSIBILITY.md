# SeikoGW 接入与扩展设计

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
