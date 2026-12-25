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
