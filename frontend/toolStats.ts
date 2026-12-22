// toolStats.ts：统计工具调用次数、失败和重复信号，供诊断面板使用。
import type { Call } from "./history";

export function toolStats(rows: Call[]) {
  type Stats = {
    name: string; // 工具名
    requests: number; // 模型提出该工具的次数
    results: number; // 看到结果的次数
    bytes: number; // 结果字节数
    carried: number; // 历史再次携带的字节数
    peak: number; // 单次结果最大字节数
    example: string; // 峰值对应的请求 ID
  };
  const groups = new Map<string, Stats>();
  const requested = new Map<string, string>(),
    seen = new Set<string>();
  function group(name: string, id: string) {
    let g = groups.get(name);
    if (!g) {
      g = {
        name,
        requests: 0,
        results: 0,
        bytes: 0,
        carried: 0,
        peak: 0,
        example: id,
      };
      groups.set(name, g);
    }
    return g;
  }
  for (const row of [...rows].sort((a, b) => a.At - b.At)) {
    // 同一会话、任务、供应商和账号内，同一个工具调用 ID 只统计一次。
    const scope = JSON.stringify([
      row.Session || row.ID,
      row.Task?.ID,
      row.Provider,
      row.AccountRef,
    ]);
    for (const t of row.Requested ?? []) {
      const key = scope + t.ID;
      if (requested.has(key)) continue;
      requested.set(key, t.Name);
      group(t.Name, row.ID).requests++;
    }
    for (const t of row.Tools ?? []) {
      const key = scope + t.ID;
      const g = group(requested.get(key) ?? t.Name, row.ID);
      if (seen.has(key)) {
        g.carried += t.Bytes;
        continue;
      }
      seen.add(key);
      g.results++;
      g.bytes += t.Bytes;
      if (t.Bytes > g.peak) {
        g.peak = t.Bytes;
        g.example = row.ID;
      }
    }
  }
  return [...groups.values()].sort(
    (a, b) => b.bytes + b.carried - a.bytes - a.carried,
  );
}
