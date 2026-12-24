import type { PublishedModel } from "./desktop";
export function candidates(entries: PublishedModel[]) {
  const groups = new Map<string, PublishedModel[]>();
  for (const m of entries) {
    if (
      !m.ID.startsWith("api/") ||
      !m.Chat ||
      m.Hidden ||
      !m.Upstream ||
      !m.Source.Provider
    )
      continue;
    const list = groups.get(m.Upstream) ?? [];
    list.push(m);
    groups.set(m.Upstream, list);
  }
  const count = (rows: PublishedModel[]) =>
    new Set(rows.map((x) => x.Source.Provider)).size;
  return [...groups].sort(
    ([x, a], [y, b]) => count(b) - count(a) || x.localeCompare(y),
  );
}
export async function compare(
  entries: PublishedModel[],
  run: (id: string) => Promise<string>,
  update: (id: string, result: string) => void,
  signal: AbortSignal,
) {
  if (
    !entries.length ||
    entries.length > 4 ||
    new Set(entries.map((e) => e.Upstream)).size !== 1 ||
    new Set(entries.map((e) => e.Source.Provider)).size !== entries.length
  )
    throw Error("请选择同一模型，每家供应商限一个账号");
  for (const e of entries) {
    if (signal.aborted) return;
    update(e.ID, "检查中…");
    try {
      const value = await run(e.ID);
      update(e.ID, value);
    } catch (error) {
      update(e.ID, String(error));
    }
  }
}
