import { useView } from "./Explore";
// Models.tsx：模型库。按来源同步目录，控制显示隐藏，并可对单个模型做能力测试。
import { Disclosure } from "./Disclosure";
import { ModelInfo } from "./ModelInfo";
import { groupModels, sourceKey, toggleClosed } from "./modelSources";
import { readMarks, visibleModels, type Marks } from "./modelPrefs";
import { BookOpen, Star, Eye, EyeOff } from "lucide-react";
import { useState } from "react";
import { ChevronDown, RefreshCw, Search, Copy } from "lucide-react";
import { logo } from "./common";
import { Probe } from "./Probe";
import { ModelEvidence, useEvidence } from "./ModelEvidence";
import type { DesktopUI } from "./useDesktop";

import { api } from "./desktop";
import { Switch } from "./common";
export function Models(ui: DesktopUI & { empty: React.ReactNode }) {
  const [probe, set] = useView("library.tab", false),
    [term, search] = useView("library.query", "");
  const [closed, fold] = useView<Record<string, boolean>>("library.fold", {});
  const [kind, setKind] = useView("library.kind", "全部");
  const matching = ui.directory.filter(
    (m) => kind === "全部" || m.Kind === kind,
  );
  const groups = groupModels(ui.sources, matching, term).filter(
    (g) => kind === "全部" || g.total,
  );
  const count = groups.reduce((n, g) => n + g.items.length, 0);
  return (
    <>
      <div className="sources pageTabs">
        {["统一目录", "供应商测试与收藏"].map((name, i) => (
          <button
            key={name}
            aria-pressed={probe === !!i}
            onClick={() => set(!!i)}
          >
            {name}
          </button>
        ))}
      </div>
      {probe ? (
        <Discovery {...ui} />
      ) : (
        <article className="library publishedLibrary">
          <div className="row catalogSearch">
            <label className="grow">
              <Search aria-hidden="true" />
              <input
                type="search"
                aria-label="搜索供应商、账号或模型 ID"
                placeholder="搜索供应商、账号或模型 ID"
                value={term}
                onChange={(e) => search(e.target.value)}
              />
            </label>
            <button onClick={() => ui.nav(1)}>管理供应商</button>
          </div>
          {ui.planError && (
            <p role="alert">无法读取订阅账号，请检查供应商设置。</p>
          )}
          {!ui.sources.length && (
            <p>
              {term.trim()
                ? "没有匹配的来源或模型"
                : "在供应商中登录订阅账号或启用 API 密钥，模型会自动同步。"}
            </p>
          )}
          <div className="sources" aria-label="按模型名推断的类别">
            {["全部", ...new Set(ui.directory.map((m) => m.Kind))].map((k) => (
              <button
                key={k}
                aria-pressed={k === kind}
                onClick={() => setKind(k)}
              >
                {k}{" "}
                {
                  ui.directory.filter((m) => k === "全部" || m.Kind === k)
                    .length
                }
              </button>
            ))}
          </div>
          <div className="catalogSummary">
            <small role="status">
              {groups.length} 个来源 · {count}{" "}
              个模型。关闭后统一网关不再转发，独立线路不受影响。
            </small>
            <details>
              <summary>同步与分类说明</summary>
              <small>
                启动时及每 6
                小时刷新，失败保留旧目录。按名称推断分类，协议标签只代表网关支持。实际兼容性请查看供应商测试。
              </small>
            </details>
          </div>
          <Disclosure
            icon={BookOpen}
            title="公开模型参考库"
            meta={
              String(
                ui.directory.filter((m) => m.Meta.ReferenceAt > 0).length,
              ) + " 项匹配"
            }
          >
            <p>
              从 models.dev 下载公开目录，不上传账号或模型清单。仅为
              OpenAI、Anthropic、OpenRouter、Cerebras、DeepSeek、Mistral、xAI、Groq
              官方 API
              补充缺失字段。标准文本估价不含分层价格和附加费，优先使用手动和上游报价。更新仅影响后续请求。
            </p>
            <div className="row">
              <label>
                <input
                  type="checkbox"
                  checked={ui.reference.auto}
                  disabled={ui.reference.pending}
                  onChange={(e) => ui.reference.enable(e.target.checked)}
                />{" "}
                每日自动更新
              </label>
              <button
                disabled={ui.busy || ui.reference.pending}
                onClick={() => ui.reference.update(false)}
              >
                下载或更新
              </button>
              <button
                disabled={ui.busy || ui.reference.pending}
                onClick={() => ui.reference.update(true)}
              >
                移除参考库
              </button>
              <small role="status">{ui.reference.status}</small>
            </div>
          </Disclosure>
          {ui.sources.length > 0 && !groups.length && (
            <div className="row catalogEmpty">
              <span className="grow">当前条件下没有匹配的模型。</span>
              <button
                onClick={() => {
                  search("");
                  setKind("全部");
                }}
              >
                清除筛选
              </button>
            </div>
          )}
          {groups.map(({ source, items, total }) => {
            const key = sourceKey(source);
            const issue = ui.sourceStatus[key];
            const status = issue?.state;
            const open = !closed[key];
            return (
              <section key={key} className="sourceGroup publishedGroup">
                <div className="row">
                  <button
                    className="bare grow"
                    aria-expanded={open}
                    onClick={() => fold(toggleClosed(closed, key))}
                  >
                    <ChevronDown className={open ? "" : "folded"} />
                    {logo(source.url)}
                    <b className="grow">{source.Label}</b>
                    <span className="sourceType">{source.kind}</span>
                    <span>
                      {items.length === total
                        ? total
                        : items.length + " / " + total}{" "}
                      个模型
                    </span>
                  </button>
                  {source.kind !== "本地" && !source.remote && (
                    <button
                      disabled={status === "loading"}
                      title={"刷新 " + source.Label}
                      aria-label={"刷新 " + source.Label}
                      onClick={() =>
                        ui.refreshSource(
                          source.Provider,
                          source.Key,
                          source.Plan,
                        )
                      }
                    >
                      <RefreshCw />
                      {status === "loading"
                        ? "同步中"
                        : status === "failed"
                          ? "重试"
                          : null}
                    </button>
                  )}
                </div>
                {issue?.state === "failed" && (
                  <div className="row syncIssue" role="alert">
                    <small className="grow">
                      {issue.message}
                      {!issue.saved && total > 0 && " 当前显示上次同步的模型。"}
                    </small>
                    {issue.account && (
                      <button onClick={() => ui.nav(1)}>管理账号</button>
                    )}
                  </div>
                )}
                {!total && status === "ready" && (
                  <small>此来源未返回可用模型。</small>
                )}
                {open &&
                  items.map((m) => (
                    <div key={m.ID} className="row modelLine">
                      <div
                        className="grow"
                        style={{ overflowWrap: "anywhere" }}
                      >
                        <b>{m.Name}</b>
                        <ModelInfo m={m} ui={ui} />
                      </div>
                      <small className="modelProtocols">
                        {m.Kind} ·{" "}
                        {[
                          m.Chat && "Chat",
                          m.Responses && "Responses",
                          m.Messages && "Messages",
                        ]
                          .filter(Boolean)
                          .join(" / ") || "不分发"}
                      </small>
                      <small className="modelWindow" title="上下文窗口">
                        {m.Context ? m.Context / 1000 + "K" : "—"}
                      </small>
                      <button
                        title="复制统一模型 ID"
                        onClick={() =>
                          ui.run(() => ui.copy(m.ID), "已复制模型 ID")
                        }
                      >
                        <Copy />
                      </button>
                      <Switch
                        label={"发布 " + m.ID}
                        on={!m.Hidden}
                        toggle={() =>
                          ui.run(() => api().SetVisible(m.ID, m.Hidden))
                        }
                      />
                    </div>
                  ))}
              </section>
            );
          })}
        </article>
      )}
    </>
  );
}
export function Discovery(ui: DesktopUI & { empty: React.ReactNode }) {
  const { rows, query, search, catalog, busy, refreshModels } = ui;
  const [closed, fold] = useView<Record<number, boolean>>(
    "library.test.fold",
    {},
  );
  const [marks, mark] = useState(readMarks);
  const [tab, filter] = useView("library.test.tab", "全部");
  function toggle(key: string, mode: "star" | "hide") {
    const next: Marks = { ...marks };
    if (next[key] === mode) delete next[key];
    else next[key] = mode;
    try {
      localStorage.setItem("seiko.modelMarks", JSON.stringify(next));
      mark(next);
    } catch {
      ui.say("偏好保存失败");
    }
  }
  const { groups, failed } = useEvidence(0);
  if (!rows.length) return ui.empty;
  const term = query.trim().toLowerCase();
  const total = rows.reduce((n, p) => n + (catalog(p.ID)?.length ?? 0), 0);
  return (
    <article className="library">
      <div className="row">
        <Search />
        <input
          aria-label="搜索模型"
          placeholder="搜索已加载的模型或供应商"
          value={query}
          onChange={(e) => {
            search(e.target.value);
            fold({});
          }}
        />
        <small>
          {rows.length} 家供应商 · 已加载 {total} 个模型
        </small>
      </div>
      <p>
        点击供应商加载目录。能力来自最近 1,000
        条网关记录，协议测试可能产生费用。
      </p>
      <div className="sources">
        {["全部", "收藏", "向量", "音频", "图像视频", "其他", "隐藏"].map(
          (t) => (
            <button
              key={t}
              aria-pressed={tab === t}
              onClick={() => {
                filter(t);
                fold({});
              }}
            >
              {t}
            </button>
          ),
        )}
        <small>按模型名分类 · 收藏置顶</small>
      </div>
      {rows.map((p) => {
        const models = catalog(p.ID);
        const pending =
          p.Keys.some((k) => k.Source === "pending") &&
          !p.Keys.some((k) => k.Enabled && k.Source !== "pending");
        const matches =
          models &&
          visibleModels(models, p.ID, marks, tab).filter((m) =>
            (m + " " + p.Name).toLowerCase().includes(term),
          );
        const open = !!models && !closed[p.ID];
        return (
          <div key={p.ID} className="sourceGroup">
            <div className="row">
              <button
                className="bare grow"
                aria-expanded={open}
                disabled={busy || (!models && !p.Enabled)}
                onClick={() => {
                  if (pending) {
                    ui.choose(p.ID);
                    ui.nav(1);
                    return;
                  }
                  if (!models) void refreshModels(p.ID);
                  else fold(toggleClosed(closed, p.ID));
                }}
              >
                {logo(p.URL)}
                <div className="grow">
                  <b>{p.Name}</b>
                  <small>
                    {new URL(p.URL).host} ·{" "}
                    {
                      p.Keys.filter((k) => k.Enabled && k.Source !== "pending")
                        .length
                    }{" "}
                    把启用密钥{" "}
                    {p.Keys.some(
                      (k) => k.Enabled && k.Source !== "pending",
                    ) && (
                      <span>
                        {" "}
                        · 备注{" "}
                        {p.Keys.filter(
                          (k) => k.Enabled && k.Source !== "pending",
                        )
                          .map((k) => k.Name || "#" + k.ID)
                          .join("、")}
                      </span>
                    )}
                  </small>
                </div>
                {!p.Enabled
                  ? "已停用"
                  : models
                    ? matches?.length + " 个模型"
                    : pending
                      ? "前往补填"
                      : "加载模型"}
                <ChevronDown
                  style={{ transform: open ? "rotate(180deg)" : "" }}
                />
              </button>
              {models && (
                <button
                  disabled={busy || !p.Enabled}
                  aria-label={"刷新 " + p.Name}
                  onClick={() => refreshModels(p.ID)}
                >
                  <RefreshCw />
                </button>
              )}
            </div>
            {open &&
              matches?.map((m) => (
                <div className="row modelLine" key={m}>
                  {tab !== "隐藏" && (
                    <button
                      aria-label={"收藏 " + m}
                      aria-pressed={marks[JSON.stringify([p.ID, m])] === "star"}
                      onClick={() => toggle(JSON.stringify([p.ID, m]), "star")}
                    >
                      <Star
                        fill={
                          marks[JSON.stringify([p.ID, m])] === "star"
                            ? "#ffbf47"
                            : "none"
                        }
                      />
                    </button>
                  )}
                  <button
                    aria-label={(tab === "隐藏" ? "恢复 " : "隐藏 ") + m}
                    onClick={() => toggle(JSON.stringify([p.ID, m]), "hide")}
                  >
                    {tab === "隐藏" ? <Eye /> : <EyeOff />}
                  </button>
                  <ModelEvidence
                    model={m}
                    url={p.URL}
                    calls={groups.get(JSON.stringify([p.ID, m])) ?? []}
                    failed={failed}
                  />
                  <button
                    aria-label={"复制 " + m}
                    onClick={() => ui.run(() => ui.copy(m), "已复制模型 ID")}
                  >
                    <Copy />
                  </button>
                  {p.Enabled && <Probe id={p.ID} model={m} />}
                  <button
                    disabled={busy || !p.Enabled}
                    title={
                      ui.running
                        ? "查看运行中的网关，停止后可修改"
                        : "预填网关设置"
                    }
                    onClick={() => {
                      if (ui.running) {
                        ui.nav(3);
                        return;
                      }
                      ui.choose(p.ID);
                      ui.route(m);
                      ui.go(3);
                    }}
                  >
                    {ui.running
                      ? ui.state?.Route === p.ID &&
                        (!ui.state.Model || ui.state.Model === m)
                        ? "网关可用"
                        : "查看网关"
                      : "用于网关"}
                  </button>
                </div>
              ))}
            {open && !matches?.length && (
              <p>{models?.length ? "没有匹配的模型" : "供应商返回了空列表"}</p>
            )}
          </div>
        );
      })}
    </article>
  );
}
