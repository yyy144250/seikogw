import type { TraceScope, TraceSpan, TraceStatus } from "./traceRun";

export type TraceQuery = TraceScope & {
  days: number;
  status: string;
  name: string;
  offset: number;
  snapshot?: number;
  to?: number;
};

type Totals = {
  calls: number;
  durationMs: number;
  metered: number;
  priced: number;
  input: number;
  output: number;
  costUsd: number;
};

export type TraceStats = Totals & {
  runs: number;
  ok: number;
  error: number;
  canceled: number;
  unknown: number;
  modelErrors: number;
  cached: number;
  cacheReports: number;
  reasoning: number;
  reasoningReports: number;
  dropped: number;
  perSuccessUsd?: number;
};

export type Breakdown = Totals & {
  name: string;
  provider?: string;
  kind?: TraceSpan["kind"];
  errors: number;
};

export type TraceRow = Totals & {
  traceId: string;
  name: string;
  status: TraceStatus;
  startedAt: number;
  dropped: number;
};

export type TraceReport = {
  scope: TraceScope;
  from: number;
  to: number;
  snapshot: number;
  stats: TraceStats;
  models: Breakdown[];
  steps: Breakdown[];
  stages: Breakdown[];
  limited: boolean;
  rows: TraceRow[];
  names: string[];
};

export const pageSize = 20;

// New filters and refresh start a fresh rolling window. Only paging pins both
// boundaries, even when returning to the first page.
export function firstPage(q: TraceQuery): TraceQuery {
  const { app, environment, days, name, status } = q;
  return { app, environment, days, name, status, offset: 0 };
}
export function tracePage(
  q: TraceQuery,
  report: TraceReport,
  delta: 1 | -1,
): TraceQuery {
  return {
    ...q,
    offset: q.offset + delta * pageSize,
    to: report.to,
    snapshot: report.snapshot,
  };
}
export function successNote(s: TraceStats) {
  if (!s.ok) return "没有成功的运行";
  if (s.unknown) return "有运行未确认业务结果";
  if (s.dropped) return "有步骤缺失";
  if (!s.calls) return "未记录模型调用";
  if (s.priced < s.calls) return "有调用未计价";
  return "筛选内总费用 ÷ 成功次数";
}
