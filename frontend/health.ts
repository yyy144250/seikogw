import type { Audit } from "./anomaly";
export type Metrics = {
  Requests: number;
  Success: number;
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
