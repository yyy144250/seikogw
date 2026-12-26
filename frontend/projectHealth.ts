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
export type Selection = Pick<HealthReport, "Period" | "Snapshot"> & {
  Key: string;
};
export type Driver = {
  Key: string;
  Before: Usage;
  After: Usage;
  Contribution: number | null;
};
export type Drivers = {
  Summary: Pulse;
  Series: import("./usageFacts").Slice[];
  Targets: Driver[];
  Purposes: Driver[];
};
export function changeStory(p: Pulse) {
  const m = p.Tokens;
  if (!m)
    return !p.Before.Requests || !p.After.Requests
      ? "只有一期有记录，先看已有的调用。"
      : "两期有请求缺少计量，只列出已知用量。";
  const leading =
    Math.abs(m.Volume) > Math.abs(m.PerRequest) ? "请求次数" : "单次平均用量";
  if (!m.Delta)
    return m.Volume
      ? "两期 Token 相同，请求次数与每次用量的变化相互抵消。"
      : "两期 Token 和请求次数均未变化。";
  const direction = m.Delta > 0 ? "增加" : "减少";
  const reason =
    Math.abs(m.Volume) === Math.abs(m.PerRequest)
      ? "请求次数和单次用量的影响相同"
      : "变化主要来自" + leading;
  return (
    "本期" +
    direction +
    " " +
    Math.abs(m.Delta).toLocaleString("en-US") +
    " Token，" +
    reason +
    "。"
  );
}

export function groupQuery(
  q: Selection,
  mode: "Targets" | "Purposes",
  group: Driver,
  when: "before" | "after",
): Query {
  return {
    ...healthQuery(q, q.Key, when),
    ...(mode === "Targets" ? { Target: group.Key } : { Purpose: group.Key }),
  };
}
