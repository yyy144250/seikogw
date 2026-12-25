# SeikoGW Extension SDK

供扩展页面使用的 TypeScript 客户端。API v1 使用页面专属的 MessagePort，运行时无 npm 依赖。桌面宿主决定可调用的方法和实际授权。只加载你已审阅且信任的本地代码。

## 本地构建

在 SDK 目录使用 Node.js 22 和 npm 运行：

```sh
npm ci --ignore-scripts
npm test
npm pack
```

`npm test` 会先编译 ESM 和类型声明。可在另一个项目中用 `npm install /path/to/seikogw-extension-sdk-0.1.0.tgz` 安装刚打出的本地包。无需发布到 npm。也可在构建后按目录使用 npm 的 `file:` 依赖。

## 页面接入

入口脚本应静态导入 SDK。模块加载时开始监听握手，普通浏览器页面没有宿主，无法查询数据。不要在服务端执行入口模块。

```ts
import { seiko, SeikoError } from "@seikogw/extension-sdk";

async function showUsage() {
  try {
    await seiko.ready();
    document.documentElement.dataset.theme = seiko.theme;
    const usage = await seiko.usage.summary({ period: "7d" });
    return usage.requests;
  } catch (error) {
    if (error instanceof SeikoError) throw new Error(error.message);
    throw error;
  }
}
```

| 接口                                            | 说明                                                                                                       |
| ----------------------------------------------- | ---------------------------------------------------------------------------------------------------------- |
| `ready()`                                       | 等待 API v1 握手，最多 10 秒。初始化失败后重新加载页面。                                                   |
| `host` / `extension`                            | 握手后可读的宿主名、API 和应用版本，以及扩展 ID、名称、版本和权限列表。                                    |
| `theme`                                         | 当前主题为 `light` 或 `dark`。                                                                             |
| `onThemeChange(fn)`                             | 订阅主题变化，返回取消订阅的函数。                                                                         |
| `usage.summary({period}, {signal, timeoutMs}?)` | 返回 `Promise<UsageSummary>`。支持 AbortSignal，默认超时为 10 秒，可设 1 到 60,000 毫秒，仍受宿主限制。    |
| `dispose()`                                     | 结束整个页面的 SDK 连接，使待处理调用失败。离开页面时 SDK 自动清理。单个组件卸载时只取消自己的订阅与查询。 |

SDK 错误类型为 `SeikoError`。可按 `code` 区分 `not_ready`、`closed`、`protocol`、`timeout`、`invalid_params`、`canceled` 和宿主返回的错误。错误消息只按文本展示。未经授权、超时或取消时不要用零值替代查询结果。

## 用量摘要

在清单中声明 `usage:read-summary`。若需要金额，另申请 `usage:read-cost`。SDK 只查询已有的本机网关出口记录，不能通过此方法访问凭证、对话、项目路径或请求明细。

- `period` 可选 `today`、`7d`、`30d`。以宿主返回的 `from`、`until` 毫秒时间戳为准。
- `requests` 为请求数。`success`、`failed`、`canceled`、`unconfirmed` 区分响应结果。协议完成不能证明任务交付。
- `known` 为有计量的请求数，计量覆盖为 `known / requests`，无请求时没有覆盖率。`input` 和 `output` 是上报 Token 数，`cached` 属于输入的一部分。缓存统计只覆盖 `cacheReported` 条请求，不能在覆盖不同的情况下用全部输入计算缓存命中率。
- `subscription` 为订阅请求数，`priced` 为有计价的请求数。`costAccess` 表示是否能读取金额。`costUSD` 是已计价小计，未授权或缺计价时为空。订阅用量不折算金额。

`null` 和实际的 0 必须分别展示。接口只提供结构化统计，SDK 不持久化查询结果。
