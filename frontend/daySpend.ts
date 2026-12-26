import type { ContextReport } from "./contextMetrics";
import type { DailyOpportunity } from "./costOpportunity";
import type { Activity, Query } from "./activity";
import type { Spend } from "./sessionSpend";
import type { HomeReport } from "./homeFacts";

export type Cutoff = Pick<HomeReport, "Day" | "AsOf" | "Snapshot">;
export type DailyGroup = Omit<Spend, "Kind"> & { Kind: string };
type Ranks = {
  Count: number;
  Tokens: DailyGroup[] | null;
  Cost: DailyGroup[] | null;
};
export type DaySpend = Cutoff & {
  Contexts?: Record<string, ContextReport> | null;
  Opportunities?: DailyOpportunity[] | null;
  Totals: Activity["Totals"];
  Sessions: Ranks;
  Purposes: Ranks;
  Names: Record<string, string>;
  Unassigned: DailyGroup;
  Categories: Spend[] | null;
};

export function dailyQuery(
  d: Cutoff,
  filter: Pick<Query, "Session" | "Purpose" | "ID" | "Outcome"> = {},
): Query {
  return {
    ...filter,
    From: d.Day,
    Until: d.AsOf + 1,
    Snapshot: d.Snapshot,
    Outlet: true,
  };
}
export function dayShare(
  t: Activity["Totals"],
  total: Activity["Totals"],
  cost: boolean,
) {
  const n = cost ? t.Cost : t.Input + t.Output;
  const all = cost ? total.Cost : total.Input + total.Output;
  if (!(cost ? t.Priced : t.Known) || all <= 0) return "";
  return ((100 * n) / all).toFixed(1) + "%";
}

// A purpose can have the same label as a session. Only look up the
// gateway's five ranked session keys, never a label or the row position.
export function dayContext(d: DaySpend, sessions: boolean, key: string) {
  if (sessions && d.Contexts && Object.hasOwn(d.Contexts, key))
    return d.Contexts[key];
}

export function dayGrowth(profile?: ContextReport) {
  const g = profile?.Growth;
  if (!g?.Requests) return;
  if (g.Requests === 1) return "今日仅 1 次请求，无法比较相邻变化";
  if (!g.Compared) return "今日没有可比较的相邻请求";
  const changes = [
    g.Rise && "最多增加 " + g.Rise.Delta.toLocaleString("zh-CN") + " 字节",
    g.Fall &&
      "最多减少 " + Math.abs(g.Fall.Delta).toLocaleString("zh-CN") + " 字节",
  ].filter(Boolean);
  return (
    "今日 " +
    g.Compared.toLocaleString("zh-CN") +
    " 对相邻请求可比 · " +
    (changes.join(" · ") || "入口体积均持平")
  );
}

// Preserve the day ranking, including sessions that only have structural
// evidence. PeakID is a link into this exact snapshot, never a step number.
export function dailyCandidates(
  report: DaySpend,
  tipsFor: (profile?: ContextReport) => import("./contextCoach").Tip[],
) {
  return (report.Sessions.Tokens ?? []).flatMap(({ Kind: Session, PeakID }) => {
    const profile = dayContext(report, true, Session);
    const tips = tipsFor(profile);
    const opportunity = report.Opportunities?.find(
      (r) => r.Session === Session,
    )?.Opportunity;
    return tips.length || opportunity
      ? [{ Session, PeakID, profile, tips, opportunity }]
      : [];
  });
}
