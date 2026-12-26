import type { Usage } from "./usageFacts";
import type { Query } from "./activity";
import type { Range } from "./Explore";

export type ProjectPeriod = Range & { Days: number; Previous: number };
export type Pulse = {
  Before: Usage;
  After: Usage;
  Tokens: { Delta: number; Volume: number; PerRequest: number } | null;
  CostDelta: number | null;
};
export type HealthRow = Pulse & { Key: string; Label: string };
export type HealthReport = {
  Period: ProjectPeriod;
  Snapshot: number;
  Rows: HealthRow[];
  Assigned: Pulse;
  Unassigned: Pulse;
};
export type SortKey = "变化" | "用量" | "失败";

export function projectTitle(row: HealthRow) {
  const suffix = " / " + row.Key;
  return row.Label.endsWith(suffix)
    ? row.Label.slice(0, -suffix.length)
    : row.Label;
}

export function displayRows(rows: HealthRow[], filter: string, sort: SortKey) {
  const needle = filter.trim().toLowerCase();
  const result = rows.filter((r) => r.Label.toLowerCase().includes(needle));
  if (sort === "变化") return result;
  return result.sort((a, b) => {
    const x = a.After,
      y = b.After;
    if (sort === "失败") return y.FailedCalls - x.FailedCalls;
    if (!y.Known || !x.Known) return Number(!!y.Known) - Number(!!x.Known);
    return y.Input + y.Output - x.Input - x.Output;
  });
}
export function signed(n: number) {
  return (
    (n > 0 ? "+" : n < 0 ? "−" : "") +
    Math.abs(n).toLocaleString("en-US", { maximumFractionDigits: 1 })
  );
}
export function comparison(p: Pulse) {
  if (!p.After.Requests) return "本期无记录";
  if (!p.Before.Requests) return "上期无记录";
  return p.Tokens ? signed(p.Tokens.Delta) : "计量不全";
}
export function leadingChange(r: HealthReport) {
  // Rows are ordered by signed change, with unknowns at the bottom.
  const first = r.Rows[0];
  const covered = r.Rows.filter((x) => x.Tokens !== null).length;
  const measured = first?.Tokens;
  if (!measured) return { covered, title: "暂时无法比较两期用量" };
  if (measured.Delta <= 0) return { covered, title: "可比项目的用量均未增加" };
  const row = first;
  return { covered, title: projectTitle(row) + " 增长最多", row };
}

export function healthQuery(
  r: Pick<HealthReport, "Period" | "Snapshot">,
  key: string,
  which: "before" | "after" = "after",
): Query {
  const { Previous, From, Until } = r.Period;
  return {
    Outlet: true,
    Snapshot: r.Snapshot,
    ...(key === "-" ? { Unassigned: true } : { ProjectID: key }),
    ...(which === "before" ? { From: Previous, Until: From } : { From, Until }),
  };
}
