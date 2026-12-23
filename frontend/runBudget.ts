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
