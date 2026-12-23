// usageStats.ts：汇总请求、Token、费用和耗时。缺少用量的记录不按零费用处理。
import type { Call } from "./history";
export function summarize(rows: Call[]) {
  const groups = new Map<
    string,
    {
      provider: number; // 供应商 ID
      model: string; // 实际模型名
      count: number; // 请求次数
      known: number; // 报告了用量的次数
      input: number; // 输入 Token
      output: number; // 输出 Token
      cache: number; // 缓存读取 Token
      cost: number; // 已计价费用
      priced: number; // 已计价次数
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
  // 时间跨度不足一天时按小时分桶，否则按天分桶，避免图表挤成一根柱。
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

// performanceSummary 用最近秩分位数统计成功请求的首段和总耗时。0 表示没有观察到首段输出。
export function performanceSummary(rows: Call[]) {
  const ok = rows.filter((r) => r.Status >= 200 && r.Status < 300);
  function percentile(values: number[], p: number) {
    const samples = values
      .filter((n) => Number.isFinite(n) && n > 0)
      .sort((a, b) => a - b);
    return samples[Math.ceil(samples.length * p) - 1];
  }
  const failures = new Map<number, number>();
  for (const r of rows)
    if (r.Status >= 400)
      failures.set(r.Status, (failures.get(r.Status) ?? 0) + 1);
  return {
    success: ok.length,
    first: percentile(
      ok.map((r) => r.FirstMS),
      0.5,
    ),
    p95: percentile(
      ok.map((r) => r.DurationMS),
      0.95,
    ),
    retries: rows.reduce((n, r) => n + Math.max(0, (r.Attempts || 0) - 1), 0),
    sessions: new Set(rows.map((r) => r.Session).filter(Boolean)).size,
    failures: [...failures].sort((a, b) => b[1] - a[1]),
  };
}

// Keep each highlight linked to the original sample, including failed calls.
export function highlights(rows: Call[]) {
  const results: { label: string; value: string; id: string }[] = [];
  function top(
    label: string,
    score: (r: Call) => number,
    format: (n: number) => string,
  ) {
    let max = 0,
      id = "";
    for (const r of rows) {
      const n = score(r);
      if (n > max) {
        max = n;
        id = r.ID;
      }
    }
    if (id) results.push({ label, value: format(max), id });
  }
  top(
    "最大输入",
    (r) => (r.Known ? r.Input : 0),
    (n) => n.toLocaleString() + " Token",
  );
  top(
    "最慢首段",
    (r) => r.FirstMS,
    (n) => Math.round(n) + " ms",
  );
  top(
    "最高估算",
    (r) => (r.Priced ? r.Cost : 0),
    (n) => "$" + n.toFixed(6),
  );
  top(
    "最近失败",
    (r) => (r.Status >= 400 ? r.At : 0),
    (n) => new Date(n).toLocaleString(),
  );
  return results;
}
