import type { State } from "./desktop";
import type { LiveSnapshot } from "./liveRequests";

type StopState = Pick<
  State,
  "Runs" | "Clients" | "Managed" | "Task" | "LatestProject"
>;

// 实时列表只保留有限的明细。使用网关给出的总数，读取失败不能当作零。
export function stopImpact(
  state: StopState,
  live: Pick<LiveSnapshot, "Total"> | null,
) {
  const effects: string[] = [];
  const runs = state.Runs?.length ?? 0;
  const launchers = Object.keys(state.Clients ?? {}).length;
  const managed = state.Managed?.length ?? 0;
  if (runs)
    effects.push(`结束 ${runs} 个独立任务入口，取消进行中的交接和审查。`);
  if (state.Task?.Name) effects.push("结束共享入口的任务计量。");
  if (launchers) effects.push(`移除 ${launchers} 个终端启动器。`);
  // LatestProject 仅代表最后一个项目启动器，不能用它推算数量。
  if (state.LatestProject) effects.push("项目专属终端的启动命令也会失效。");
  if (managed)
    effects.push(
      `保留 ${managed} 个已登记的客户端配置，重启网关后请核对接入。`,
    );
  const requests =
    !live || !Number.isSafeInteger(live.Total) || live.Total < 0
      ? "无法读取进行中的请求数。"
      : live.Total
        ? `检查时有 ${live.Total} 个请求正在处理。`
        : "检查时未发现进行中的请求。";
  return { requests, effects };
}
