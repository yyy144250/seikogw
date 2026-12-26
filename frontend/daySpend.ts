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
