# 用量洞察 · 独立 React 扩展

在 SeikoGW 中按今天、近 7 天和近 30 天查看本机网关的请求结果、Token 和计价覆盖。数据来自桌面宿主的只读汇总接口。页面不接触模型密钥、对话、项目路径或单条请求，也不会发起模型调用。

## 构建和加载

在仓库根目录使用 Node.js 22 和 npm 运行以下命令。SDK 只需构建一次，示例通过本地依赖引用已编译的 SDK。

```sh
(cd packages/extension-sdk && npm ci --ignore-scripts && npm test)
(cd examples/extensions/usage-insights && npm ci --ignore-scripts && npm test)
```

1. 在支持扩展的 SeikoGW 中加载本地目录，选择 `examples/extensions/usage-insights`。该目录应同时包含 `seikogw.extension.json` 和 `dist/`。
2. 核对扩展 ID `example.usage-insights`、来源和代码，再授权启用。查看请求数和 Token 需要 `usage:read-summary`。只给这一项，页面会显示「金额未授权」。如需预估金额，再授予 `usage:read-cost`。
3. 打开「用量洞察」，切换时段。没有历史数据时会显示空状态。点击「刷新」只会再次读取本地统计。
4. 将 `src/main.tsx` 的标题「用量洞察」改成「我的用量」，在本目录运行 `npm run build`。在宿主重新加载这项扩展，核对变更后重新授权启用，再打开即可查看新标题。

宿主读取已构建的静态资源。直接打开 HTML 没有宿主连接，无法查询数据。只加载已审阅且信任的代码。

## 放到仓库外开发

先按上文安装依赖，再从仓库根目录执行。下列命令会创建一个独立的临时副本，把 SDK 的本地目录依赖替换为打包文件。无需发布 npm 包或引入桌面前端。

```sh
out="$(mktemp -d)"
(cd packages/extension-sdk && npm pack --pack-destination "$out")
(cd examples/extensions/usage-insights && cp -R src test package*.json index.html vite.config.ts tsconfig.json seikogw.extension.json "$out")
(cd "$out" && npm install --ignore-scripts ./seikogw-extension-sdk-0.1.0.tgz && npm test)
echo "$out"
```

如需切换到这个副本，先从宿主移除之前登记的同 ID 扩展。仅运行时可将清单和 `dist/` 一起复制到固定的本地目录。不要注册随时可能被系统清理的临时目录供日常使用。

## 设计和验证

- `src/main.tsx` 在加载时接入 [SDK](../../../packages/extension-sdk/README.md)，切换时段、刷新或卸载时取消旧查询。页面跟随宿主主题。
- `src/Report.tsx` 展示已上报的输入和输出。缓存读取包含在输入里。已计价小计不包含订阅与其他未计价请求。缺失的计量和实际为零分开显示。
- `vite.config.ts` 让 React、SDK 和页面代码打包为单个脚本，样式合并为单个文件，资源引用使用相对路径。
- `npm test` 检查类型、构建产物及报表静态渲染。与宿主的实际连接和重新加载按上文操作验证。
