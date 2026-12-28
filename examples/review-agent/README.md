# 独立代码审查 Agent

在仓库根目录用 Node.js 22、npm 和 Go 运行 `bash scripts/trace-agent.sh`。脚本把 SDK 和应用分别复制到临时目录，安装锁定依赖，执行 `npm pack`，再使用压缩包编译运行示例。首次安装需要 npm 网络或已准备好的缓存。模型请求只访问本机临时服务，凭证、代码片段和价格均为演示数据。脚本退出会关闭采集器并清理本次临时目录。

[入口](src/main.ts)用 OpenAI 客户端发起规划请求，解析函数调用参数，实际调用只读的 `read_diff`，把结果交还模型并检查最终意见。运行成功意味着拿到了有效审查意见，要求修改也算成功。模型回复由[本机服务](src/mock.ts)按输入生成。

| 操作 | 变更 | 预期 |
| --- | --- | --- |
| review | 42 | 工具成功，给出修改建议 |
| review | 43 | 工具找不到变更，已产生一次模型用量 |
| review-incomplete | 44 | 首次 429，客户端重试后给出建议 |
| review-incomplete | 45 | 审查通过，最后一次请求没有上报用量 |

[核验程序](verify.mjs)通过独立 CLI 读取总计、模型、步骤和时间线。它会重发一条记录验证幂等，检查失败成本，并确认数据库中没有示例正文或明文写入凭证。只看 `review` 时，成功和失败合计估算 0.001 美元，共一次成功。全选时有两次调用费用未知。

- `bash scripts/trace-agent.sh --keep` 保留独立的临时演示库并输出路径，可用 CLI 继续分析。
- `bash scripts/trace-agent.sh --send` 向已开启的本机采集器提交四条演示记录。需要先注册 `review-agent / demo`，设置单价及 `SEIKO_TRACE_TOKEN`。重复运行会产生新的业务运行编号。此模式只验证应用发送结果。

SDK 可独立安装。业务接入见 [TypeScript SDK](../../packages/trace-sdk/README.md)。
