import type { Call } from "./history";
export type Query = {
  Purpose?: string;
  WithPurposes?: boolean;
  Model?: string;
  Provider?: string;
  Account?: string;
  Target?: string;
  Session?: string;
  Launcher?: string;
  Line?: string;
  Outlet?: boolean;
  ID?: string;
  Task?: string;
  Client?: string;
  Shared?: boolean;
  Project?: string;
  ProjectID?: string;
  Unassigned?: boolean;
  Revision?: string;
  From?: number;
  Until?: number;
  Snapshot?: number;
  Offset?: number;
  Limit?: number;
  Outcome?: "success" | "failure" | "unknown" | "canceled" | "";
};
export type Activity = {
  Purposes?: Record<string, { Count:number; Failures:number; Unconfirmed:number; Canceled:number; Totals: Activity["Totals"] }>;
  Choices?: Record<string,string[]>;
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
// Relay records describe a hop. Only the gateway handling the exit counts usage.
export function meteringSummary({ Relayed, Totals: t }: Pick<Activity, "Relayed" | "Totals">) {
  const scope = Relayed ? ["纯中转 " + fmt(Relayed) + " 条"] : [];
  if (Relayed && !t.Requests) return [...scope, "用量在出口计入"];
  const usage = t.Known
    ? fmt(t.Input + t.Output) + " Token" + (t.Known < t.Requests ? "（部分）" : "")
    : "用量未上报";
  return [
    ...scope,
    (Relayed ? "本机出口 " : "") + usage,
    t.Priced ? usd(t.Cost) + " · " + fmt(t.Priced) + " 条计价" : "暂无计价",
  ];
}
export const clientName = (id?: string) =>
  id?.startsWith("peer/")
    ? "远端授权"
    : {
        workbuddy: "WorkBuddy",
        codebuddy: "CodeBuddy IDE / CLI",
        codex: "Codex CLI",
        claude: "Claude Code",
        "codex-app": "Codex 桌面端",
        "codex-login": "Codex 原生 · 经网关",
      }[id || ""] ||
      id ||
      "共享 / 未识别";
const reasons: Record<string, string> = {
  truncated: "达到输出上限",
  context_limit: "上下文达到上限",
  conflict: "结束证据冲突",
  filtered: "内容被过滤",
  refused: "模型拒绝回答",
  incomplete: "生成未完成",
  failed: "生成失败",
  stop: "正常停止",
  tools: "请求调用工具",
  unknown: "原因待核实",
};
export function generationLabel(reason?: string) {
  return reason ? reasons[reason] || "原因待核实" : "未采集";
}
export function transportLabel(r: Pick<Call, "StreamEnd">) {
  const labels: Record<string, string> = {
    none: "非流式",
    complete: "已收到结束事件",
    missing: "缺少结束事件",
    incomplete: "未完成事件",
    failed: "收到错误事件",
    unknown: "未确认",
    canceled: "连接取消",
  };
  return r.StreamEnd ? labels[r.StreamEnd] || "未确认" : "旧记录 · 未采集";
}
export const outcome = (
  r: Pick<Call, "Status" | "Failure" | "Outcome" | "StreamEnd" | "Generation">,
) =>
  r.Outcome === "canceled"
    ? "已取消"
    : r.Outcome === "unknown"
      ? "未确认"
      : r.Outcome === "failure"
        ? r.Generation === "context_limit"
          ? "上下文超限"
          : r.Generation === "truncated"
            ? "已截断"
            : r.Generation === "filtered"
              ? "被过滤"
              : r.Generation === "refused"
                ? "已拒绝"
                : r.Generation === "incomplete" || r.StreamEnd === "incomplete"
                  ? "未完成"
                  : "失败"
        : r.Generation === "tools"
          ? "工具交接"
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

// Keep switching result filters on the same recorded population. Only an
// explicit refresh may move to a newer snapshot; offsets belong to one filter.
export function outcomeFilter(q: Query, value: Query["Outcome"], snapshot?: number): Query {
  return { ...q, Outcome: value, Offset: 0, Snapshot: q.Snapshot || snapshot };
}

export function requestBadge(r: Pick<Call, "Status" | "Failure" | "Outcome" | "StreamEnd" | "Generation" | "Path">) {
  if (r.Path === "local") return { label: "快照", http: "", tone: "neutral" };
  const label = outcome(r);
  const tone = r.Outcome === "failure" || label === "失败"
    ? "bad"
    : label === "成功" ? "ok"
    : label === "未确认" ? "pending" : "neutral";
  return { label, tone, http: r.Status > 0 ? "HTTP " + r.Status : "无状态码" };
}
