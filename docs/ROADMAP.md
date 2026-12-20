# 从本地代理到一次编程任务的成本报告

[产品设计](PRODUCT.md) · [技术流程](ARCHITECTURE.md) · [运行网关](../README.md)

## 已经可以验证的能力

- HTTP 网关支持 Chat 与 Responses 原生转发，Messages 文本、部分工具调用和 SSE 可转换到 Chat。Responses 仍要求上游支持该协议。
- 当前按模型和场景筛选、按优先级和权重选择目标。支持 429 冷却、失败重试和被动恢复。已有的虚拟 Key 与请求额度是可选保护机制。
- 服务商可通过 Go 存储接口增删改查。启动时读取 SQLite，按环境策略绑定目标。SQLite 已升级到 v4，支持稳定 ID、多把凭证、独立开关及 macOS 钥匙串引用。供应商和凭证变更支持 SIGHUP 刷新。
- 进程内指标和日志能看到请求数、重试、基础 Token 和费用估算。当前尚无跨重启请求历史、任务归属和缓存单独计价。

## 接下来按什么顺序交付

```mermaid
flowchart LR
    A["当前：网关、CLI 和 macOS 桌面版"] --> B["真实厂商兼容验证"]
    B --> C["Codex 实测与桌面接入"]
    C --> D["请求追踪与成本报告"]
    D --> E["兼容性体检与协议扩展"]
    E --> F["可解释路由和预算"]
    F --> G["项目隔离和发布"]
```

| 阶段 | 用户要完成的事 | 可验证的交付条件 |
| --- | --- | --- |
| 1 · 个人网关 | 用自己的 Key 调用一个原生 Responses 模型 | 旧库升级后模型引用仍有效。可管理多把 Key，独立停用后新请求跳过它。凭证进入系统密钥链。CLI 可列出模型、切换配置，并验证 Codex 调用与恢复 |
| 2 · 桌面与托盘 | 不打开终端也能接入应用 | macOS 优先。桌面与 CLI 共享网关，接入前预览并备份，断开时保护接入后用户自行修改的字段 |
| 3 · Token 分析 | 找出一项任务里成本最高的请求 | 用含工具调用、重试和缓存的固定样例对账，区分厂商报告、本地估算和未知项。默认无正文落盘 |
| 4 · 模型体检 | 选出适合编程工具的模型 | 分开验证 Chat、Responses、Messages 与流式工具回传。原生、转换、真实客户端验证分别标识。优先验证 Claude Code，单独记录 Cursor 各端限制 |
| 5 · 路由和预算 | 了解为什么换模型，避免超支 | 每次选择有可复核的排除理由。跨供应商默认关闭。并发预算预留与结算可测试，队列阻塞不影响强制预算判断 |
| 6 · 产品完善 | 在不同项目安全使用并升级 | 项目级策略可收紧权限，提供诊断、清理和备份恢复。公布测量环境、延迟与资源占用，验证安装和升级 |

## 近期课程

第 11 课已完成 [SQLite 版本管理与安全迁移](https://docs.qq.com/space/DZXZrZFNNVXF1VXF2?resourceId=eoCkBybDpcWy&mode=wiki_mode)。第 12–22 课已实现以下功能。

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

第 21 课使用真实 Codex CLI 与模拟 Responses 上游验证文本流。真实厂商和工具调用仍需验证。后续优先考虑请求级 Token 记录、费用核算与任务归属。

初期不做团队账户、转售充值、扩展市场或独立聊天产品。后续迭代以真实任务中可复现的问题为依据。
