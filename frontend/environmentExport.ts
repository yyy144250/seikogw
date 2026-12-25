// Never export values from unrestricted labels, IDs or free text. Unknown
// fields added by future clients are left out until reviewed individually.
const fields = new Set([
  "入口档位",
  "最终出站档位",
  "入口模型 / 组",
  "出站模型",
  "客户端",
  "调用用途",
  "设备",
  "内置入口",
  "启动器版本",
  "预期选择",
  "供应商",
  "来源类型",
  "账号引用",
  "入口协议",
  "最终协议",
  "协议回退",
  "传输方式",
  "入口输出上限",
  "上下文设置",
  "工具定义字节",
  "省略工具数",
  "协议结束",
  "生成原因",
  "请求结果",
]);
const effort = [
  "未指定",
  "none",
  "minimal",
  "low",
  "medium",
  "high",
  "xhigh",
  "max",
  "ultra",
  "persistent",
];
const protocol = ["/v1/chat/completions", "/v1/messages", "/v1/responses"];
const allowed = new Map([
  ["入口档位", effort],
  ["最终出站档位", effort],
  ["入口协议", protocol],
  ["最终协议", protocol],
  ["协议回退", ["有", "无"]],
  ["传输方式", ["流式", "非流式"]],
  [
    "协议结束",
    ["none", "complete", "failed", "incomplete", "missing", "canceled"],
  ],
  ["请求结果", ["success", "failure", "canceled"]],
]);
type Entry = { Label: string; State: string; Before: string; After: string };
export function environmentExport(rows: Entry[], json: boolean) {
  const checks = rows
    .filter(
      (r) =>
        fields.has(r.Label) && ["changed", "unknown", "same"].includes(r.State),
    )
    .map((f) => {
      const enumValues = allowed.get(f.Label);
      const scrub = (v: string) => (enumValues?.includes(v) ? v : null);
      return {
        field: f.Label,
        result: f.State,
        ...(enumValues
          ? { baseline: scrub(f.Before), observed: scrub(f.After) }
          : {}),
      };
    });
  if (json)
    return JSON.stringify(
      { version: 1, kind: "seikogw.observation-diff", checks },
      null,
      2,
    );
  return [
    "SeikoGW · 环境检查 v1",
    "基线请求 → 对照请求，仅代表两次观测",
    ...checks.map((f) => {
      const state =
        f.result === "changed"
          ? "变化"
          : f.result === "unknown"
            ? "未核实"
            : "相同";
      return (
        f.field +
        " · " +
        state +
        ("baseline" in f
          ? " · " + (f.baseline ?? "—") + " → " + (f.observed ?? "—")
          : "")
      );
    }),
  ].join("\n");
}
