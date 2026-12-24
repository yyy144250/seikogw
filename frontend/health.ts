import type { Audit } from "./anomaly";
export type Metrics = {
  Requests: number;
  Success: number;
  GenerationLimited?:number;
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
export type HealthLine = {
  Checks?: Assessment[];
  Provider: number;
  Model: string;
  Current: Metrics;
  Previous: Metrics;
  Recent: { ID: string; At: number; Status: number; Audit?: Audit }[] | null;
};
export type HealthReport = {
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
export function warnings(line: HealthLine, from: number): string[] {
  const { Current: a, Previous: b } = line;
  const flags: string[] = [];
  if (dropped(a, b, 20, 10))
    flags.push(
      "请求成功率下降 · " +
        rate(b.Success, b.Requests) +
        " → " +
        rate(a.Success, a.Requests),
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
