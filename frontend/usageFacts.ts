import { fmt, usd, type Activity } from "./activity";
import type { Range } from "./Explore";
export type Usage = Activity["Totals"] & {
  Reasoning: number;
  ReasoningKnown: number;
  Issues: number;
  Completed: number;
  Truncated: number;
  Canceled: number;
  FailedCalls: number;
  Limited: number;
  Fallbacks: number;
  Retries: number;
  Last: number;
  Latest: string;
};
export type Slice = Usage & Range & { Key: string; Label: string };
type Highlight = {
  ID: string;
  Model: string;
  At: number;
  Note: string;
  Tokens: number;
  Known: boolean;
};
export type Portfolio = {
  Summary: Usage;
  Sessions: number;
  Tasks: number;
  Projects: Slice[];
  Series: Slice[];
  Ranks: Record<string, Slice[]>;
  Biggest: Highlight[] | null;
  Problems: Highlight[] | null;
};
export const money = (v: Usage) => (v.Priced ? usd(v.Cost) : "—");
export const tokens = (v: Usage) => (v.Known ? fmt(v.Input + v.Output) : "—");
export const ratio = (a: number, b: number) =>
  b ? ((100 * a) / b).toFixed(1) + "%" : "—";
export const short = (v: number) =>
  Intl.NumberFormat("en", {
    notation: "compact",
    maximumFractionDigits: 1,
  }).format(v);
export const when = (at: number) =>
  new Date(at).toLocaleString("zh-CN", {
    month: "numeric",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
