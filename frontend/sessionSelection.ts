import type { BriefSource } from "./Brief";

export const MAX_SESSIONS = 5;

type Item = { key: string; title: string };
export type SessionSelection = { snapshot: number; items: Item[] };

// Keep just the local display names and stable keys. Pages from another
// snapshot must never be added to an existing comparison.
export function toggleSession(
  selection: SessionSelection | undefined,
  snapshot: number,
  item: Item,
): SessionSelection | undefined {
  if (!item.key || !Number.isSafeInteger(snapshot) || snapshot <= 0)
    return selection;
  const items = selection?.snapshot === snapshot ? selection.items : [];
  if (items.some((s) => s.key === item.key)) {
    const rest = items.filter((s) => s.key !== item.key);
    return rest.length ? { snapshot, items: rest } : undefined;
  }
  if (items.length >= MAX_SESSIONS) return selection;
  return { snapshot, items: [...items, item] };
}

export function sessionAnalysis({ snapshot, items }: SessionSelection) {
  const keys = items.map((s) => s.key);
  const source: BriefSource = {
    Kind: "session",
    Snapshot: snapshot,
    ...(keys.length === 1 ? { ID: keys[0] } : { IDs: keys }),
  };
  return {
    source,
    sessionNames: keys.length > 1 ? items.map((s) => s.title) : undefined,
  };
}
