import { useTrayNavigation } from "./useTrayNavigation";
import { backShortcut, visit } from "./viewState";
import { Page } from './navigation';
import { useRemoteChecks } from "./useRemoteChecks";
// useDesktop.ts：汇总桌面页共用状态，例如当前页、网关是否运行、供应商列表和刷新动作。
import { useDirectory } from "./useDirectory";
import { useSubscription } from "./useSubscription";
import { readMarks, visibleModels } from "./modelPrefs";
import { useState, useEffect } from "react";
import { api, type State } from "./desktop";
// 页面切换时保留网关配置和模型选择，表单中的密钥仅由弹窗持有。
export function useDesktop() {
  const loginInfo = useSubscription();
  const [login, setLogin] = useState(-1);
  const [agentModel, pickModel] = useState("");
  const [page, go] = useState<number>(Page.home),
    [state, set] = useState<State>(),
    [error, fail] = useState(""),
    [busy, wait] = useState(false);
  const [trail, remember] = useState<number[]>([]);
  const backPage = trail.at(-1);
  const models = useDirectory(state);
  const remote = useRemoteChecks(models.directory, page === 8 || page === 9);
  const [taskLink, linkTask] = useState({ model: "", filter: false, create:false });
  function openLinked(page: 8 | 9, model: string, filter = false) {
    nav(page);
    linkTask({ model, filter, create:page === Page.tasks && !filter });
  }
  const [modal, show] = useState<{
    kind: string;
    name: string;
    value: string;
  }>();
  const revealLive = useTrayNavigation(page, nav, busy || !!modal);
  const [id, select] = useState(0),
    [catalogs, save] = useState<Record<string, string[]>>({}),
    [query, search] = useState(""),
    [port, listen] = useState("8080"),
    [model, route] = useState("");
  const [toast, say] = useState("");
  const rows = state?.Providers ?? [],
    current = rows.find((p) => p.ID === id),
    running = state?.Running,
    usage = state?.Usage ?? {};
  const selected = rows.find((p) => p.ID === state?.Route);
  const base = "http://" + (state?.Address || "127.0.0.1:" + port) + "/v1";
  // 从 Go 获取清单和汇总，不在前端保存厂商密钥。
  async function sync() {
    set(await api().State());
    await models.readDirectory();
  }
  useEffect(() => {
    api().OpenHealthOnLaunch().then(open=>{if(open) go(current => current === Page.home ? Page.health : current)}).catch(()=>{});
    models.readDirectory().catch((e) => fail(String(e)));
    api()
      .Login(-1)
      .then(setLogin)
      .catch(() => setLogin(-1));
    api()
      .State()
      .then((snapshot) => {
        set(snapshot);
        if (snapshot.Running && snapshot.Address)
          listen(snapshot.Address.split(":").pop() || "8080");
        const first =
          snapshot.Providers.find(
            (p) =>
              p.Enabled &&
              p.Keys.some((k) => k.Enabled && k.Source !== "pending"),
          ) || snapshot.Providers.find((p) => p.Enabled);
        if (first) {
          select(first.ID);
        }
      })
      .catch((e) => fail(String(e)));
  }, []);
  useEffect(() => {
    if (!running) return;
    const t = setInterval(() => sync().catch((e) => fail(String(e))), 4000);
    return () => clearInterval(t);
  }, [running]);
  useEffect(() => {
    if (toast) {
      const t = setTimeout(() => say(""), 2400);
      return () => clearTimeout(t);
    }
  }, [toast]);
  useEffect(() => {
    const key = (e: KeyboardEvent) => {
      const inField = e.target instanceof Element &&
        !!e.target.closest("input, textarea, select, [contenteditable]");
      const blocked = busy || !!modal || !!document.querySelector("dialog[open]");
      if (e.key === "Escape" && !blocked && !e.isComposing) fail("");
      if (backPage !== undefined && backShortcut(e, blocked || inField)) {
        e.preventDefault();
        back();
      }
    };
    window.addEventListener("keydown", key);
    return () => window.removeEventListener("keydown", key);
  });
  // 写入成功后重新读取；即使换池失败，数据库中的开关也可能已经更新。
  async function run(fn: () => Promise<unknown>, message = "") {
    if (busy) return;
    wait(true);
    fail("");
    try {
      await fn();
      await sync();
      if (message) say(message);
    } catch (e) {
      fail(
        String(e).replace(
          /.*UNIQUE constraint failed.*/,
          "名称或凭证已存在，请检查后重试",
        ),
      );
      await sync().catch(() => {});
    } finally {
      wait(false);
    }
  }
  function close() {
    show(undefined);
    fail("");
  }
  // 按供应商、地址和启用的密钥隔离目录，避免切换账号后沿用旧列表。
  function catalogKey(provider: number, snapshot = state) {
    const p = snapshot?.Providers.find((r) => r.ID === provider);
    return JSON.stringify([
      provider,
      p?.URL,
      snapshot?.Route === provider ? snapshot.Account : 0,
      p?.Keys.filter((k) => k.Enabled).map((k) => [k.ID, k.Source]),
    ]);
  }
  function catalog(provider: number) {
    const cached = catalogs[catalogKey(provider)];
    if (cached) return cached;
    const account = state?.Route === provider ? state.Account : 0;
    const key = rows
      .find((p) => p.ID === provider && p.Enabled)
      ?.Keys.find(
        (k) =>
          k.Enabled && k.Source !== "pending" && (!account || k.ID === account),
      );
    if (!key) return;
    const names = models.directory
      .filter((m) => m.Source.Provider === provider && m.Source.Key === key.ID)
      .map((m) => m.Upstream);
    return names.length ? names : undefined;
  }
  async function loadCatalog(provider: number, snapshot = state) {
    const key = catalogKey(provider, snapshot);
    const result = [...new Set((await api().Models(provider)) ?? [])];
    save((prev) => ({ ...prev, [key]: result }));
    return result.length;
  }
  function discover(provider: number, key: number) {
    save((prev) =>
      Object.fromEntries(
        Object.entries(prev).filter(([key]) => JSON.parse(key)[0] !== provider),
      ),
    );
    if (key) models.refreshSource(provider, key, "");
  }
  function refreshModels(provider: number) {
    return run(() => loadCatalog(provider));
  }
  function choose(i: number) {
    if (i !== id) route("");
    select(i);

    search("");
  }
  function back() {
    if (backPage !== undefined && !busy && !modal) nav(backPage);
  }
  function nav(i: number) {
    remember((previous) => visit(previous, page, i));
    linkTask({ model: "", filter: false, create:false });
    go(i);
    fail("");
    if (!current && rows.length)
      choose((rows.find((p) => p.Enabled) || rows[0]).ID);
  }
  function popup(kind: string, n = "", v = "") {
    show({ kind, name: n, value: v });
    fail("");
  }
  function add(n = "", url = "") {
    popup("添加供应商", n, url);
  }
  function copy(text: string) {
    return window.runtime.ClipboardSetText(text);
  }
  const status = running ? (state.Active ? "运行中" : "转发暂停") : "未启动";
  return {
    remote,
    taskLink,
    openLinked,
    ...loginInfo,
    ...models,
    login,
    setLogin,
    agentModel,
    pickModel,
    page,
    go: nav,
    revealLive,
    backPage,
    back,
    state,
    error,
    busy,
    modal,
    id,
    catalog,
    selectable: (id: number) => {
      const models = catalog(id);
      return models && visibleModels(models, id, readMarks(), "全部");
    },
    discover,
    loadCatalog,
    refreshModels,
    query,
    search,
    port,
    listen,
    model,
    route,
    say,
    toast,
    rows,
    current,
    running,
    usage,
    selected,
    base,
    sync,
    run,
    close,
    choose,
    nav,
    popup,
    add,
    copy,
    status,
  };
}
export type DesktopUI = ReturnType<typeof useDesktop>;
