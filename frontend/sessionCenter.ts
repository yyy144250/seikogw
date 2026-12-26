import type { Activity, Query } from "./activity";
export type SessionQuery = {
  Key?: string;
  Snapshot?: number;
  Offset?: number;
  Request?: string;
  Search?: string;
  Client?: string;
  Model?: string;
  Project?: string;
  Issues?: boolean;
};
export type SessionSummary = {
  Key: string;
  Name: string;
  Client: string;
  Model: string;
  Project: string;
  Start: number;
  End: number;
  Latest: number;
  Known: number;
  Tokens: number;
  Priced: number;
  Cost: number;
  Count: number;
  Attempts: number;
  Failed: number;
  Uncertain: number;
};
export type SessionList = {
  Rows: SessionSummary[];
  Snapshot: number;
  Total: number;
};
export function sessionDuration(from: number, to: number) {
  const seconds = Math.floor((to - from) / 1000);
  if (to <= from) return "时长未知";
  if (seconds < 1) return "< 1 秒";
  if (seconds < 60) return seconds + " 秒";
  if (seconds < 3600)
    return Math.floor(seconds / 60) + " 分 " + (seconds % 60) + " 秒";
  return (
    Math.floor(seconds / 3600) +
    " 小时 " +
    Math.floor((seconds % 3600) / 60) +
    " 分"
  );
}
export function sessionTitle(item: SessionSummary) {
  return item.Name || "会话 " + item.Key.slice(0, 8);
}

// A stale or malformed response must never open a different sample.
export async function sessionSample(
  read: (query: Query) => Promise<Activity>,
  session: string,
  snapshot: number,
  id: string,
) {
  const data = await read({
    ID: id,
    Session: session,
    Snapshot: snapshot,
    Limit: 1,
  });
  const row = data.Rows[0];
  if (
    !row ||
    row.ID !== id ||
    row.Session !== session ||
    data.Snapshot !== snapshot
  )
    throw new Error("会话样本不可用");
  return row;
}

export type HandoffReport = {
  Matched: number;
  Pending: number;
  Ambiguous: number;
  Unattributed: number;
  Partial: boolean;
  Samples:
    | { Proposed: string; Returned: string; At: number; ReturnAt: number }[]
    | null;
};

export function handoffSummary(r: HandoffReport) {
  if (!r.Matched && !r.Pending && !r.Unattributed && !r.Ambiguous)
    return "缺少可配对的工具记录";
  return [
    r.Matched + " 次可配对",
    r.Pending && r.Pending + " 次未见回传",
    r.Ambiguous && r.Ambiguous + " 次待核实",
    r.Unattributed && r.Unattributed + " 次仅见结果",
  ]
    .filter(Boolean)
    .join(" · ");
}
