import type { Audit } from "./anomaly";
export type TrendPoint = {
  From: number;
  Until: number;
  Requests: number;
  Success: number;
  Streams: number;
  Interrupted: number;
  FirstSamples: number;
  P95: number;
  Latest: string;
  MissingID: string;
  P95ID: string;
};
export type Metrics = {
  Diagnostic?: string;
  Requests: number;
  Success: number;
  GenerationLimited: number;
  Truncated: number;
  Canceled: number;
  Failed: number;
  Legacy: number;
  SpeedSamples: number;
  OutputSamples: number;
  CacheSamples: number;
  OutputRate: number;
  MeanOutput: number;
  Streams: number;
  Interrupted: number;
  StreamFailures: number;
  Retries: number;
  Fallbacks: number;
  Unclassified: number;
  EffortSamples: number;
  EffortFlags: number;
  Trend?: TrendPoint[];
  Examples?: Record<string, string>;
  Unconfirmed: number;
  Retried: number;
  Limited: number;
  Measured: number;
  TextSamples: number;
  TextFlags: number;
  NameSamples: number;
  NameFlags: number;
  UsageSamples: number;
  UsageFlags: number;
  FirstSamples: number;
  P50: number;
  P95: number;
};
export type Assessment = {
  At: number;
  Kind: string;
  State: string;
  Version: number;
  MS: number;
};
export type Series = {
  Checks?: Assessment[];
  Current: Metrics;
  Previous: Metrics;
};
export type AccountHealth = Series & { SourceKind: string; AccountRef: string };
export type HealthLine = Series & {
  Provider: number;
  Model: string;
  Accounts?: AccountHealth[];
  Recent: { ID: string; At: number; Status: number; Audit?: Audit }[] | null;
};
export type HealthReport = {
  Snapshot: number;
  AssessmentWarning?: string;
  From: number;
  Until: number;
  Skipped: number;
  Lines: HealthLine[];
};
export function rate(n: number, count: number) {
  return count ? ((100 * n) / count).toFixed(1) + "%" : "—";
}
export function change(a: Metrics, b: Metrics) {
  if (!a.Requests || !b.Requests) return "无可比数据";
  const pp = Number(
    (100 * (a.Success / a.Requests - b.Success / b.Requests)).toFixed(1),
  );
  return pp === 0 ? "持平" : (pp > 0 ? "+" : "") + pp + " 个百分点";
}
export function chooseModels(lines: HealthLine[]) {
  const groups = new Map<string, HealthLine[]>();
  for (const line of lines) {
    const list = groups.get(line.Model) ?? [];
    list.push(line);
    groups.set(line.Model, list);
  }
  const count = (list: HealthLine[]) =>
    list.reduce((n, x) => n + x.Current.Requests, 0);
  return [...groups.entries()].sort((a, b) => count(b[1]) - count(a[1]));
}

type Counts = Pick<Metrics, "Requests" | "Success">;
function dropped(a: Counts, b: Counts, min: number, points: number) {
  return (
    a.Requests >= min &&
    b.Requests >= min &&
    100 * (b.Success * a.Requests - a.Success * b.Requests) >=
      points * a.Requests * b.Requests
  );
}

// The report already restricts both traffic and checks to two equal windows.
export function warnings(line: Series, from: number): string[] {
  const { Current: a, Previous: b } = line;
  const flags: string[] = [];
  if (comparable(a, b) && dropped(a, b, 20, 10))
    flags.push(
      "正常完成率下降 · " +
        rate(b.Success, b.Requests) +
        " → " +
        rate(a.Success, a.Requests),
    );
  if (
    !a.Legacy &&
    !b.Legacy &&
    dropped(
      { Requests: b.Streams, Success: b.Interrupted },
      { Requests: a.Streams, Success: a.Interrupted },
      20,
      5,
    )
  )
    flags.push(
      "流式缺少结束事件比例上升 · " +
        rate(b.Interrupted, b.Streams) +
        " → " +
        rate(a.Interrupted, a.Streams),
    );
  if (
    dropped(
      { Requests: a.Success, Success: a.Measured },
      { Requests: b.Success, Success: b.Measured },
      20,
      20,
    )
  )
    flags.push(
      "计量覆盖率下降 · " +
        rate(b.Measured, b.Success) +
        " → " +
        rate(a.Measured, a.Success),
    );
  if (
    dropped(
      { Requests: a.Measured, Success: a.CacheSamples },
      { Requests: b.Measured, Success: b.CacheSamples },
      20,
      20,
    )
  )
    flags.push(
      "缓存读取上报率下降 · " +
        rate(b.CacheSamples, b.Measured) +
        " → " +
        rate(a.CacheSamples, a.Measured),
    );
  if (
    a.FirstSamples >= 20 &&
    b.FirstSamples >= 20 &&
    b.P95 > 0 &&
    a.P95 >= 2 * b.P95 &&
    a.P95 - b.P95 >= 500
  )
    flags.push(
      "首段 P95 变慢 · " +
        Math.round(b.P95) +
        " → " +
        Math.round(a.P95) +
        " ms",
    );
  const checks = new Map<string, Counts[]>();
  for (const x of line.Checks ?? []) {
    if (x.State !== "通过" && x.State !== "未通过") continue;
    const key = x.Kind + " v" + x.Version;
    const pair = checks.get(key) ?? [
      { Success: 0, Requests: 0 },
      { Success: 0, Requests: 0 },
    ];
    const period = pair[x.At >= from ? 0 : 1];
    period.Requests++;
    if (x.State === "通过") period.Success++;
    checks.set(key, pair);
  }
  for (const [kind, [current, previous]] of checks) {
    if (dropped(current, previous, 5, 20))
      flags.push(
        kind +
          " 通过率下降 · " +
          previous.Success +
          "/" +
          previous.Requests +
          " → " +
          current.Success +
          "/" +
          current.Requests,
      );
  }
  return flags;
}

export function comparable(a: Metrics, b: Metrics) {
  return !a.Legacy && !b.Legacy && a.Requests >= 20 && b.Requests >= 20;
}

// Differences in workloads can explain different output sizes. Compare only
// observed usage for identical target names, and avoid attributing a cause.
export function outputGap(lines: HealthLine[]) {
  const measured = lines
    .filter((l) => l.Current.OutputSamples >= 20)
    .sort((a, b) => a.Current.MeanOutput - b.Current.MeanOutput);
  if (measured.length < 2) return;
  const low = measured[0],
    high = measured[measured.length - 1];
  if (
    high.Model !== low.Model ||
    high.Provider === low.Provider ||
    high.Current.MeanOutput - low.Current.MeanOutput < 512 ||
    high.Current.MeanOutput < 2 * low.Current.MeanOutput
  )
    return;
  return { low, high };
}

export const chartLabels = {
  completion: "完成率",
  latency: "首段 P95",
  missing: "缺少结束",
};
export type Chart = keyof typeof chartLabels;
export function trendValue(p: TrendPoint, metric: Chart) {
  if (metric === "latency")
    return {
      samples: p.FirstSamples,
      value: p.FirstSamples ? p.P95 : null,
      request: p.P95ID,
    };
  const missing = metric === "missing";
  const samples = missing ? p.Streams : p.Requests;
  return {
    samples,
    value: samples
      ? (100 * (missing ? p.Interrupted : p.Success)) / samples
      : null,
    request: missing ? p.MissingID : p.Latest,
  };
}

export const metricNames = {
  missing: "流式缺少结束",
  protocol: "流内失败或未完成",
  truncated: "输出截断",
  generation: "其他生成限制",
  limited: "最终限流",
  failure: "明确失败",
  unknown: "未确认",
  canceled: "客户端取消",
  effort: "推理档位变化",
  model: "返回标识差异",
  usage: "计量矛盾",
  text: "文本偏高",
  fallback: "协议回退",
  retry: "重试",
  unmeasured: "未上报计量",
  uncached: "未上报缓存读取",
  output: "输出最多",
  p95: "首段 P95 样本",
};

// One example may explain several signals.
export function evidence(metrics: Metrics) {
  const byID = new Map<string, string[]>();
  for (const [key, label] of Object.entries(metricNames)) {
    const id = metrics.Examples?.[key];
    if (!id) continue;
    const labels = byID.get(id) ?? [];
    labels.push(label);
    byID.set(id, labels);
  }
  return [...byID.entries()];
}
