import type { HealthReport } from "./projectHealth";
import type { Usage } from "./usageFacts";

export type WeeklySignal = {
  Key: string;
  Kind: string;
  Fact: string;
  Evidence: string;
  Action: string;
};
export type WeeklyReport = HealthReport & {
  Offset: number;
  Active: number;
  Comparable: number;
  Days: { From: number; Before: Usage; After: Usage }[];
  Signals: WeeklySignal[];
};

export const oldestWeek = 7;
export function weeklyFact(text: string) {
  return text.replace(/\d{4,}/g, (digits) =>
    digits.replace(/\B(?=(\d{3})+(?!\d))/g, ","),
  );
}
export function weekRange(from: number, until: number) {
  const date = (ms: number) =>
    new Date(ms).toLocaleDateString("zh-CN", {
      year: "numeric",
      month: "numeric",
      day: "numeric",
    });
  return date(from) + " – " + date(until - 1);
}

// Do not draw missing metering as zero usage. The week is keyed by local
// weekdays, including weeks where a day is not exactly 24 hours long.
export type WeeklyUnit = "请求" | "Token";
export function chartDays(report: WeeklyReport, unit: WeeklyUnit) {
  const value = (u: Usage) =>
    !u.Requests
      ? null
      : unit === "请求"
        ? u.Requests
        : u.Known === u.Requests
          ? u.Input + u.Output
          : null;
  const days = report.Days.map(({ From, Before, After }) => ({
    From,
    before: value(Before),
    after: value(After),
  }));
  return {
    days,
    peak: Math.max(
      1,
      ...days.flatMap(({ before, after }) => [before ?? 0, after ?? 0]),
    ),
  };
}

export function weekHeadline(r: WeeklyReport) {
  if (!r.Rows.length)
    return r.Unassigned.After.Requests || r.Unassigned.Before.Requests
      ? "有请求还没关联到项目"
      : "这两期都没有项目记录";
  if (!r.Active) return "本期没有已归属的请求";
  if (!r.Comparable) return "暂无项目能比较两期用量";
  const active = r.Rows.filter((x) => x.Tokens !== null);
  const higher = active.filter((x) => x.Tokens!.Delta > 0).length;
  const lower = active.filter((x) => x.Tokens!.Delta < 0).length;
  const changes = [
    higher && higher + " 个项目用量增加",
    lower && lower + " 个项目用量减少",
  ].filter(Boolean);
  return changes.join("，") || "可比项目的用量均未变化";
}
