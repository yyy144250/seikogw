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

type SyncFailure = {
  state: "failed";
  message: string;
  account: boolean;
  saved: boolean;
};
export type SyncStatus = { state: "loading" | "ready" } | SyncFailure;

// Wails may reject with a string or Error. Never display arbitrary URLs, paths or upstream bodies.
export function syncFailure(error: unknown, plan: boolean): SyncFailure {
  const reason =
    error instanceof Error
      ? error.message
      : typeof error === "string"
        ? error
        : "";
  const failed = (
    message: string,
    account = false,
    saved = false,
  ): SyncFailure => ({ state: "failed", message, account, saved });
  const match = /^(?:订阅模型目录|model discovery) HTTP (\d{3})$/.exec(reason);
  if (match) {
    const code = Number(match[1]);
    const http = "HTTP " + code + " · ";
    if (code === 401)
      return failed(
        http +
          (plan
            ? "订阅授权未通过，请在供应商页重新授权。"
            : "请检查该账号的 API 密钥。"),
        true,
      );
    if (code === 403)
      return failed(http + "目录访问被拒绝，请检查网络和账号权限。", true);
    if (code === 429) return failed(http + "请求过于频繁，请稍后重试。");
    if (code >= 500) return failed(http + "上游目录服务暂不可用，请稍后重试。");
    return failed(http + "上游未返回模型目录，请检查服务地址或接口兼容性。");
  }
  switch (reason) {
    case "订阅权限不可用，请重新授权":
    case "无法保存续期凭证，请重新授权":
    case "鉴权失败，请检查密钥和账号权限":
    case "请添加 ck_ 开头的 CodeBuddy API 密钥":
    case "没有可用的 CLI 模型，请确认账号授权":
      return failed(reason + "。", true);
    case "无法连接 OpenAI 授权服务":
    case "无法连接订阅模型目录":
    case "订阅模型目录请求超时":
      return failed(reason + "，请检查网络后重试。");
    case "授权服务繁忙，请稍后重试":
    case "订阅续期暂缓，请稍后重试或重新授权":
    case "无法读取订阅授权文件":
    case "无法读取本地模型目录":
    case "无法保存本地模型目录":
      return failed(reason + "。");
    case "目录已保存，网关更新失败":
      return failed(reason + "，请检查网关状态。", false, true);
    case "订阅目录格式错误":
    case "invalid or oversized model list":
      return failed("上游返回的模型目录格式异常或过大。");
    default:
      return failed("无法同步模型目录，请稍后重试。");
  }
}
