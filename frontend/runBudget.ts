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
