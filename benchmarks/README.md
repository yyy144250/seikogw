# SeikoBench · 本地补丁验收

想重复验证生成参数和验收行为，请看[推理档位实验](experiments/README.md)。下列单次命令继续支持已有补丁。新版比较会核对内置任务、源码摘要、规则版本与断言全集，缺少耗时或断言为 null 的单次记录不能用于已核实对照。

在可信的 SeikoGW 完整 Git 仓库根目录运行。需要 Git、本机 Go 1.26 或更高版本、指定历史快照所需的 Go 模块缓存和本机回环 HTTP 权限。首次构建 CLI 也需要本项目依赖。若使用浅克隆，先补齐题目所需的提交。验收启用本地工具链、禁止在线取模块。未准备好的缓存可能导致环境不可用。

```sh
go build -o bin/seiko-bench ./cmd/seiko-bench
bin/seiko-bench list
bin/seiko-bench check stream-format
bin/seiko-bench show reasoning-effort
bin/seiko-bench run stream-format partial fixed
bin/seiko-bench run reasoning-effort hardcoded fixed
bin/seiko-bench run stream-stop length-only fixed
```

| 题目与起点 | base（无改动） | 部分修复 | fixed（历史修复的实现文件） |
| --- | --- | --- | --- |
| [流式响应 502](stream-format/README.md) · `af4c9f9` | 0/10 | `partial` 只处理大小写，1/10 | `96b4fc7`，10/10 |
| [推理档位](reasoning-effort/task.json) · `5ccc131` | 5/14 | `hardcoded` 一律写 high，4/14 | `91177c7`，14/14 |
| [输出截断误报](stream-stop/task.json) · `c9d1b12` | 9/17 | `length-only` 只识别 Chat 的 length，11/17 | `dc36b0e` 中的相关实现，17/17 |

每行是一道题，分数是通过的断言数量。用 `bin/seiko-bench run reasoning-effort base hardcoded` 查看表面修复的代价。它修好了 405 和 501 的 high，但给未指定档位、只有 summary 和空档位的请求强加了 high。B 未通过全部验收，预期退出码为 1。

## 复验一次截断误报

运行 `bin/seiko-bench run stream-stop base length-only`（预期退出码 1）。即便 HTTP 200 且收到了结束标记，生成仍可能因长度上限而停止。局部修复识别了 Chat 的 length，复查也不再把下一次同样的截断当成恢复。再运行 `bin/seiko-bench run stream-stop length-only fixed`，查看内容过滤、工具交接、相互矛盾的结束原因和 Messages 的两种限制如何改变结果。检查通过只说明这些模拟输入符合约定，不能证明线上请求恢复或工具已经执行。

桌面端进入「工程评测 → 内置示例 → 输出截断误报」。页面按各题 `example.json` 的完整断言名展示 A 的预期结果，B 必须通过整套检查。点「选择仓库并复验 A / B」后，程序从所选仓库读取固定提交，在独立临时副本中编译、执行两份内置补丁，再使用实测结果替换预期。单次复验只在本页显示，不计入实验历史。维护示例时运行 `go test ./cmd/seikogw -run '^TestBenchExamples$' -count=1` 核对每项预期与实际行为。

「新建模拟实验」另行验证固定补丁、模拟客户端或真实 Codex CLI 与模拟上游的集成。这些模式都不让真实模型生成代码，无法用于模型排名。

## 操作与报告

- `list` 列出编译进工具的题目。`check` 校验清单、测试范围及验收文件是否存在，环境在实际运行时检查。`show` 显示任务说明、起点、可改范围和内置补丁名。
- `prepare TASK NEW_DIR` 把源码导出到新目录，不覆盖已有目录。目的地由用户管理。实际验收总是重新准备临时副本，不读取导出目录中的修改。
- `run [-json] TASK A [B]` 支持单次验收或两份补丁对照。A 是比较基线，B 是最终候选。两者分别应用到原始快照。只需判断是否修复时可用 `base` 作 A。
- `compare [-json] A.json B.json` 只读取两份单次记录，不执行代码。请使用来自可信验收端的原始报告。旧接口 `seiko-bench [-json] suite.json before.jsonl after.jsonl` 保持可用，只比较断言，无法核实实验条件。

```sh
reports=$(mktemp -d)
bin/seiko-bench prepare stream-format "$reports/source"
bin/seiko-bench run -json stream-format partial > "$reports/a.json" || test "$?" -eq 1
bin/seiko-bench run -json stream-format fixed > "$reports/b.json"
bin/seiko-bench compare "$reports/a.json" "$reports/b.json"
bin/seiko-bench run -json reasoning-effort base fixed > "$reports/pair.json"
```

退出码 0 表示最后一个候选通过，1 表示验收可信但最后一个候选有失败，2 表示参数、环境、执行或证据有问题，或条件不可比。双候选输出包含两次运行与差异，不能当作单次记录再次输入。

单次记录 v1 含 UTC 起止时间、本地验收纳秒数、候选补丁 SHA256、变更文件、断言及条件。条件包含任务与规则版本、起始提交、源码与验收摘要、实际 Go 版本、平台、编译策略、时限与证据来源。相同条件且证据完整才输出修复和回退。条件不同为 `different_conditions`，证据不全为 `insufficient_evidence`。报告不认证来源。时间包括准备副本、编译与运行，缓存和机器负载可变，不能据此排名。没有执行模型，故没有模型成本、模型耗时或真实用量。

## 信任范围与扩展

仅运行自己已审阅、信任的仓库、任务和补丁。临时副本不携带 Git 历史。验收端在应用补丁和检查修改范围之后注入测试。题目和参考修复是公开资料，验收不能证明模型未见过答案。独立目录、文件核对与超时都不提供系统级沙箱。编译和测试会以本机用户权限运行，仍可访问宿主文件与网络。不要把陌生 PR、下载的补丁或自动生成的代码直接交给此工具执行。

内置任务也可接收经过人工审阅的本地补丁。用 `-trust-a` 或 `-trust-b` 分别提供已核对的 64 位十六进制 SHA256，并在对应候选位置填文件路径，例如 `bin/seiko-bench run -trust-b "$APPROVED_SHA256" stream-format partial ./reviewed.patch`。仅接受不超过 2 MiB 的补丁。摘要只确认内容一致，不能证明安全。不要自动对陌生补丁计算摘要后传入。

新增同类题时在本目录新增子目录，按 [task.json](stream-format/task.json) 描述任务。v1 固定完整 Git 提交、源码清单、可修改的 Go 实现文件、保护清单、环境提示、1～600 秒单次时限和一个 Go 测试入口。未列为可改的文件默认受保护。用 [suite.json](stream-format/suite.json) 列出子测试全名，把独立验收存入 `acceptance.go.txt`，可选添加已审阅的 `*.patch`。变更题意或规则时更新对应 revision。重新编译后生效，运行时不从当前工作区加载可执行配置。
