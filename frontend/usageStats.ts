import type { Call } from "./history";
export function summarize(rows: Call[]) {
  const groups = new Map<
    string,
    {
      provider: number;
      model: string;
      count: number;
      known: number;
      input: number;
      output: number;
      cache: number;
      cost: number;
      priced: number;
    }
  >();
  const buckets = new Map<
    number,
    { input: number; output: number; count: number }
  >();
  let input = 0,
    output = 0,
    cache = 0,
    reason = 0,
    cost = 0,
    priced = 0,
    known = 0;
  const hourly =
    rows.reduce((max, r) => Math.max(max, r.At), 0) -
      rows.reduce((min, r) => Math.min(min, r.At), Infinity) <
    86400000;
  for (const r of rows) {
    const model = r.Upstream || r.Model || "未知模型";
    const key = JSON.stringify([r.Provider, model]);
    const g = groups.get(key) ?? {
      provider: r.Provider,
      model,
      count: 0,
      known: 0,
      input: 0,
      output: 0,
      cache: 0,
      cost: 0,
      priced: 0,
    };
    groups.set(key, g);
    g.count++;
    if (r.Priced) {
      priced++;
      cost += r.Cost;
      g.priced++;
      g.cost += r.Cost;
    }
    if (!r.Known) continue;
    known++;
    g.known++;
    input += r.Input;
    output += r.Output;
    cache += r.Cached;
    reason += r.Reasoning;
    g.input += r.Input;
    g.output += r.Output;
    g.cache += r.Cached;
    const d = new Date(r.At);
    const at = hourly ? d.setMinutes(0, 0, 0) : d.setHours(0, 0, 0, 0);
    const bucket = buckets.get(at) ?? { input: 0, output: 0, count: 0 };
    bucket.input += r.Input;
    bucket.output += r.Output;
    bucket.count++;
    buckets.set(at, bucket);
  }
  return {
    input,
    output,
    cache,
    reason,
    cost,
    priced,
    known,
    hourly,
    series: [...buckets].sort(([a], [b]) => a - b).slice(-24),
    models: [...groups.values()].sort(
      (a, b) => b.input + b.output - a.input - a.output,
    ),
  };
}

export function accountUsage(
  rows: Call[] | undefined,
  kind: string,
  ref: string,
) {
  if (!rows) return " · 统计暂不可用";
  const group = rows.filter(
    (r) => r.SourceKind === kind && r.AccountRef === ref,
  );
  if (!group.length) return " · 暂无可归属记录";
  const s = summarize(group);
  return (
    " · " +
    group.length +
    " 条 · " +
    group.filter((r) => r.Status >= 400).length +
    " 次失败 · " +
    (s.known
      ? (s.input + s.output).toLocaleString() + " 已报告 Token"
      : "用量未知")
  );
}
