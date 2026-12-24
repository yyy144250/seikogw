import type { State } from "./desktop";
export type Entry = State["Clients"][string];
export function launchLabel(entry: Entry) {
  const r = entry.Latest;
  if (!entry.Revision) return "独立线路 · 无配置版本证据";
  if (!r)
    return entry.Opened
      ? "已请求打开终端，等待首次请求记录"
      : "已配置，等待新终端首次请求记录";
  const result =
    r.Outcome === "canceled"
      ? "已取消"
      : r.Outcome === "unknown"
        ? "完成情况未确认"
        : r.Outcome === "failure"
          ? r.Generation === "context_limit"
            ? "上下文已满"
            : r.Generation === "truncated"
              ? "输出达到上限，回复已截断"
              : r.Generation === "filtered"
                ? "内容被过滤"
                : r.Generation === "refused"
                  ? "模型拒绝回答"
                  : r.StreamEnd === "incomplete"
                    ? "回复未完成"
                    : "请求失败"
          : r.Outcome === "success"
            ? r.Generation === "tools"
              ? "已请求工具，执行结果待核对"
              : r.StreamEnd === "complete"
                ? "流式回复已结束"
                : "请求成功"
            : "待核对";
  return (
    (r.Model === entry.Model ? "入口模型一致" : "入口模型不同 · " + r.Model) +
    " · " +
    result
  );
}
