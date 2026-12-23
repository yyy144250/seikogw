// modelSources.ts：把模型目录按来源分组，并生成稳定的来源键。
import type { PlanAccount, PublishedModel, State } from "./desktop";

type Source = PublishedModel["Source"];
export function sourceKey(
  s: Pick<Source, "Plan" | "Provider" | "Key"> & { remote?: string },
) {
  if (s.remote) return s.remote;
  return s.Plan ? "plan/" + s.Plan : "api/" + s.Provider + "/" + s.Key;
}

export function modelSources(rows: State["Providers"], plans: PlanAccount[]) {
  const sources: ModelSource[] = plans.map((a) => ({
    Provider: 0,
    Key: 0,
    Plan: a.ID,
    Label: "ChatGPT · " + a.AccountRef.slice(0, 8),
    url: "https://api.openai.com",
    kind: "订阅",
  }));
  for (const p of rows) {
    if (!p.Enabled) continue;
    for (const k of p.Keys ?? []) {
      if (k.Enabled && k.Source !== "pending")
        sources.push({
          Provider: p.ID,
          Key: k.ID,
          Plan: "",
          Label: p.Name + " · " + k.Name + " #" + k.ID,
          url: p.URL,
          kind: "API",
        });
    }
  }
  return sources;
}
export type ModelSource = Source & {
  remote?: string;
  url: string;
  kind: string;
};
export function groupModels(
  sources: ModelSource[],
  models: PublishedModel[],
  query: string,
) {
  const q = query.trim().toLowerCase();
  const groups = new Map(
    sources.map((s) => [
      sourceKey(s),
      { source: s, items: [] as PublishedModel[] },
    ]),
  );
  if (models.some((m) => m.ID.startsWith("group/")))
    groups.set("api/0/0", {
      source: {
        Provider: 0,
        Key: 0,
        Plan: "",
        Label: "路由组",
        url: "",
        kind: "本地",
      },
      items: [],
    });
  for (const m of models) {
    if (m.ID.startsWith("peer/")) {
      const remote = m.ID.split("/").slice(0, 2).join("/");
      if (!groups.has(remote))
        groups.set(remote, {
          source: { ...m.Source, remote, url: "", kind: "远端" },
          items: [],
        });
      groups.get(remote)!.items.push(m);
    } else groups.get(sourceKey(m.Source))?.items.push(m);
  }
  return [...groups.values()].flatMap(({ source, items }) => {
    const match = (source.Label + " " + source.kind).toLowerCase().includes(q);
    const hits = match
      ? items
      : items.filter((m) => (m.Name + " " + m.ID).toLowerCase().includes(q));
    return match || hits.length
      ? [{ source, items: hits, total: items.length }]
      : [];
  });
}

// State polling must not trigger another remote discovery. Serialize replacements
// for a source so an earlier response cannot overwrite the refreshed catalog.
export function syncQueue(load: (s: ModelSource) => Promise<void>) {
  const known = new Map<string, string>();
  const pending = new Map<string, ModelSource>();
  const active = new Set<string>();
  async function drain(key: string) {
    if (active.has(key)) return;
    active.add(key);
    try {
      while (pending.has(key)) {
        const s = pending.get(key)!;
        pending.delete(key);
        await load(s);
      }
    } finally {
      active.delete(key);
    }
  }
  function refresh(s: ModelSource) {
    const key = sourceKey(s);
    pending.set(key, s);
    void drain(key);
  }
  function reconcile(sources: ModelSource[]) {
    const current = new Set(sources.map(sourceKey));
    for (const key of known.keys())
      if (!current.has(key)) {
        known.delete(key);
        pending.delete(key);
      }
    for (const s of sources) {
      const key = sourceKey(s);
      if (known.get(key) === s.url) continue;
      known.set(key, s.url);
      refresh(s);
    }
  }
  return { refresh, reconcile };
}

export function toggleClosed<K extends string | number>(
  closed: Record<K, boolean>,
  key: K,
) {
  return { ...closed, [key]: !closed[key] };
}
