import type { State } from "./desktop";
export function budgetStatus(
  task: Pick<State["Task"], "Uncertain" | "Limit" | "Used" | "USD" | "Spent">,
  paused: boolean,
) {
  const text = paused
    ? "线路暂停"
    : task.Uncertain
      ? "费用待确认"
      : task.USD > 0 && task.Spent >= task.USD
        ? "已达费用阈值"
        : task.Limit > 0 && task.Used >= task.Limit
          ? "次数已用完"
          : "可用";
  return { ready: text === "可用", text };
}

export type ProcessView = {
  Running: number;
  Approval: number;
  Exited: number;
  Failed: number;
  Unknown: number;
};
export function processStatus(v: ProcessView) {
  const states = [
    ["运行中", v.Running],
    ["等待审批", v.Approval],
    ["正常退出", v.Exited],
    ["异常退出", v.Failed],
    ["状态未知", v.Unknown],
  ] as const;
  return (
    states
      .filter(([, count]) => count > 0)
      .map(([label, count]) => label + " " + count)
      .join(" · ") || "尚未启动"
  );
}

export function callResult(u: State["Usage"]) {
  if (!u.Calls) return null;
  const ms = u.LastMS;
  const elapsed =
    ms >= 1000
      ? (ms / 1000).toFixed(2) + " 秒"
      : ms < 1
        ? "<1 毫秒"
        : Math.round(ms) + " 毫秒";
  const success = u.LastStatus >= 200 && u.LastStatus < 300;
  return {
    success,
    elapsed,
    label: success ? "最近一次成功" : "最近一次失败 · " + u.LastStatus,
    rate:
      ((100 * u.Successes) / u.Calls).toLocaleString("zh-CN", {
        maximumFractionDigits: 1,
      }) + "%",
  };
}

export function taskNotice(r: State["Runs"][number]) {
  if (r.Process.Approval > 0) return "等待审批，请到执行终端确认";
  if (r.ReviewState === "执行失败" || r.Process.Failed > 0) return "执行失败";
  const budget = budgetStatus(r.Task, r.Paused);
  if (!budget.ready) return budget.text;
  const t = r.Task;
  if (t.Limit > 0 && t.Used >= t.Limit * 0.8)
    return "剩余 " + (t.Limit - t.Used) + " 次请求";
  if (t.USD > 0 && t.Spent >= t.USD * 0.8) return "已使用至少 80% 费用预算";
  return "";
}
