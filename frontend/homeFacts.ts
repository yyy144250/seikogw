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
export function setupHint(source: boolean, connected: boolean) {
  if (connected)
    return {
      title: "等待首次调用",
      note: "在已接入的工具中正常使用模型，回来查看线路、用量和响应结果。",
    };
  if (source)
    return {
      title: "接入开发工具",
      note: "选好客户端和模型，按接入提示打开开发工具。",
    };
  return {
    title: "连接第一个开发工具",
    note: "已有 Codex 登录可直接接入。使用其他来源时，请先添加订阅或 API 供应商。",
  };
}
