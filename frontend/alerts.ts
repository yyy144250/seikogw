export const categories = {
  auth: "授权异常",
  limit: "限流与预算",
  burst: "连续失败",
  wait: "等待超过 30 秒",
  change: "参数与模型变化",
};
export type Category = keyof typeof categories;
export type Alert = {
  Key: string;
  Title: string;
  At: number;
  Request: string;
  Model: string;
  Purpose: string;
  Category: Category;
  Count: number;
};
export type AlertPage = { Snapshot: number; Expires?: number; Items: Alert[] };
export type Preferences = { silent?: boolean; disabled?: Category[] };
export function activeAlerts(
  alerts: Alert[],
  prefs: Preferences,
  now: number,
  muted: Map<string, number>,
) {
  if (prefs.silent) return [];
  return alerts
    .filter(
      (a) =>
        a.At <= now &&
        (a.Category === "wait" || now - a.At <= 600000) &&
        !prefs.disabled?.includes(a.Category) &&
        (muted.get(a.Key) || 0) <= now,
    )
    .sort((a, b) => b.At - a.At);
}

export function alertSnapshot(p: AlertPage, now: number) {
  return p.Expires && now >= p.Expires ? 0 : p.Snapshot;
}
