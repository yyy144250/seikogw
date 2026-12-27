import type { Call } from "./history";
import type { Portfolio, Usage } from "./usageFacts";
export type LaunchObservation = {
  Client: string;
  ID: string;
  Model: string;
  Key: string;
  Revision: string;
  At: number;
};
export type HomeReport = {
  Snapshot: number;
  Day: number;
  Until: number;
  AsOf: number;
  ActiveClients: number;
  Today: Portfolio;
  Previous: Usage;
  Launches: LaunchObservation[] | null;
  Recent: Call[];
};

// Incomplete metering is a coverage change, not a measured cost decrease.
export function difference(
  a: Usage,
  b: Usage,
  field: "Requests" | "Issues" | "Tokens" | "Cost",
  print: (n: number) => string,
) {
  if (!b.Requests) return "昨日同期无请求";
  if (
    field === "Cost" &&
    (a.Priced !== a.Requests || b.Priced !== b.Requests || !a.Priced)
  )
    return "计价不全，不算涨跌";
  if (
    field === "Tokens" &&
    (a.Known !== a.Requests || b.Known !== b.Requests || !a.Known)
  )
    return "计量不全，不算涨跌";
  const delta =
    field === "Tokens"
      ? a.Input + a.Output - b.Input - b.Output
      : a[field] - b[field];
  return delta === 0
    ? "与昨日同期持平"
    : "较昨日同期 " + (delta > 0 ? "+" : "−") + print(Math.abs(delta));
}

// Codex can be connected with its own login and no saved API providers.
export function setupHint(
  source: boolean,
  connected: boolean,
  running = true,
  codexBackup = false,
) {
  if (connected)
    return {
      next: running ? "wait" : "gateway",
      title: running ? "等待首次调用" : "已有配置，先检查网关",
      note: running
        ? "网关已启动，配置是否生效还要看实际请求。"
        : "配置会保留，网关启动后才能接收请求。",
    };
  if (codexBackup)
    return {
      next: "client",
      title: "核对 Codex 接入",
      note: running
        ? "网关已启动，Codex 尚未绑定。请核对原端口，按提示恢复接入。"
        : "网关已停止。请到客户端接入页核对原端口，按提示恢复接入。",
    };
  if (source)
    return {
      next: "client",
      title: "接入开发工具",
      note: "选好客户端和模型，按接入提示打开开发工具。",
    };
  return {
    next: "client",
    title: "连接第一个开发工具",
    note: "已登录 Codex？直接选择客户端，用现有账号开始。",
  };
}

// Issue signals can overlap. Describe the outcomes separately, never add
// a 429, a truncation and a failed call together to estimate failures.
export function issueNote(a: Usage) {
  const pending = a.Requests - a.Completed - a.Canceled - a.FailedCalls;
  if (!a.Requests) return "暂无出口请求";
  const parts = [];
  if (a.FailedCalls) parts.push(a.FailedCalls + " 次失败");
  if (pending > 0) parts.push(pending + " 次未确认");
  if (!parts.length && a.Truncated) parts.push(a.Truncated + " 次截断");
  if (!parts.length && a.Limited) parts.push(a.Limited + " 次限流");
  return parts.join(" · ") || (a.Issues ? "查看提示" : "暂无异常提示");
}
