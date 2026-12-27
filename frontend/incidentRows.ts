import type { Diagnosis } from "./Incidents";
type Group = NonNullable<Diagnosis["Groups"]>[number];

// Visual folding only. Never feed these runs into recurrence or recovery counts.
export function incidentRows(groups: Group[]) {
  const rows: Group[][] = [];
  let last: string | undefined;
  for (const g of groups) {
    const key =
      !g.Title &&
      !g.Similar &&
      g.State === "unknown" &&
      g.Count === 1 &&
      g.Status &&
      g.Client &&
      g.Model
        ? JSON.stringify([
            g.Kind,
            g.Purpose,
            g.Status,
            g.Client,
            g.Model,
            g.Provider,
            g.Account,
            g.Project,
            g.Outcome,
            g.Reason,
          ])
        : undefined;
    if (key && key === last) rows[rows.length - 1].push(g);
    else rows.push([g]);
    last = key;
  }
  return rows;
}

// Diagnose already paginates newest first. Rank only this page, keeping ties
// chronological. A visual fold or a Similar count is never a recurrence.
function priority(g: Group) {
  if (g.Outcome === "canceled") return 5;
  if (g.State === "completed") return 4;
  if (g.State === "failed") return 0;
  if (g.Outcome !== "failure") return 3;
  return !g.Similar && g.Count > 1 ? 1 : 2;
}

export function incidentList(groups: Group[], prioritize: boolean) {
  const rows = incidentRows(groups);
  if (prioritize) rows.sort(([a], [b]) => priority(a) - priority(b));
  return rows.map((items, index) => {
    const g = items[0];
    const folded = items.length > 1;
    const status =
      {
        completed: "后续正常",
        changed: "条件变化",
        failed: "仍有异常",
        handoff: "工具交接",
      }[g.State] || (g.Similar || folded ? "条件未核实" : "待核对");
    const count = folded
      ? `本页 ${items.length} 条相似记录`
      : g.Similar && g.Count > 1
        ? `${g.Count} 次相似失败`
        : `${g.Count} 次`;
    const first = prioritize && index === 0 && priority(g) <= 2;
    return { items, status, count, first };
  });
}
