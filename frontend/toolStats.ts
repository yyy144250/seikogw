import type { Call } from "./history";

export function toolStats(rows: Call[]) {
  type Stats = {
    name: string;
    requests: number;
    results: number;
    bytes: number;
    carried: number;
    peak: number;
    example: string;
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
