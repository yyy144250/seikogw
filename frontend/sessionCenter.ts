export type SessionQuery = {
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
