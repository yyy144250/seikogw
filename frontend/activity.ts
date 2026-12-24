import type { Call } from "./history";
export type Query = {
  ID?: string;
  Task?: string;
  Client?: string;
  Shared?: boolean;
  Project?: string;
  Revision?: string;
  From?: number;
  Until?: number;
  Snapshot?: number;
  Offset?: number;
  Limit?: number;
  Outcome?: "success" | "failure" | "unknown" | "canceled" | "";
};
export type Activity = {
  Rows: Call[];
  Snapshot: number;
  Count: number;
  Successful: number;
  Canceled: number;
  Unconfirmed: number;
  Failures: number;
  Relayed: number;
  Attempts: number;
  Fallbacks: number;
  OtherRetries: number;
  Unclassified: number;
  HighestID: string;
  HighestCost: number;
  Totals: {
    Requests: number;
    Known: number;
    Input: number;
    Output: number;
    Cached: number;
    ReadReported: number;
    Written: number;
    WriteReported: number;
    Priced: number;
    Subscription: number;
    Cost: number;
  };
};
export type Overview = {
  Today: Activity;
  Recent: Call[];
  Day: number;
  Until: number;
};
export const fmt = (n: number) => n.toLocaleString();
export const usd = (v: number) =>
  v > 0 && v < 0.000001
    ? "< $0.000001"
    : "$" + v.toFixed(6).replace(/0{1,4}$/, "");
export const clientName = (id?: string) =>
  id?.startsWith("peer/")
    ? "远端授权"
    : {
        workbuddy: "WorkBuddy",
        codebuddy: "CodeBuddy IDE / CLI",
        codex: "Codex CLI",
        claude: "Claude Code",
        "codex-app": "Codex 桌面端",
      }[id || ""] ||
      id ||
      "共享 / 未识别";
export const outcome = (
  r: Pick<Call, "Status" | "Failure" | "Outcome" | "StreamEnd">,
) =>
  r.Outcome === "canceled"
    ? "已取消"
    : r.Outcome === "unknown"
      ? "未确认"
      : r.Outcome === "failure"
        ? r.StreamEnd === "incomplete"
          ? "未完成"
          : "失败"
        : r.Failure || r.Status >= 400
          ? "失败"
          : r.Status >= 200 && r.Status < 300
            ? "成功"
            : "未知";
export function measures(p: Activity) {
  const t = p.Totals;
  return [
    [
      "已记录请求",
      fmt(p.Count),
      p.Count ? "成功 " + p.Successful + " · 失败 " + p.Failures : "暂无成功率",
    ],
    [
      "已上报 Token",
      t.Known ? fmt(t.Input + t.Output) : "—",
      t.Known + " / " + t.Requests + " 条有计量",
    ],
    [
      "缓存读取",
      t.ReadReported ? fmt(t.Cached) : "—",
      "写入 " + (t.WriteReported ? fmt(t.Written) : "未报告"),
    ],
    [
      "预估费用",
      t.Priced ? usd(t.Cost) : "—",
      t.Priced + " 条计价 · " + t.Subscription + " 条订阅",
    ],
  ];
}
