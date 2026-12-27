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
export function setupHint(source: boolean, connected: boolean, running = true) {
  if (connected)
    return {
      next: running ? "wait" : "gateway",
      title: running ? "等待首次调用" : "已有配置，先检查网关",
      note: running
        ? "网关已启动，配置是否生效还要看实际请求。"
        : "配置会保留，网关启动后才能接收请求。",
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
