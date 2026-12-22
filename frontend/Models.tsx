import { readMarks, visibleModels, type Marks } from "./modelPrefs";
import { Star, Eye, EyeOff } from "lucide-react";
import { useState } from "react";
import { ChevronDown, RefreshCw, Search, Copy } from "lucide-react";
import { logo } from "./common";
import { Probe } from "./Probe";
import { ModelEvidence, useEvidence } from "./ModelEvidence";
import type { DesktopUI } from "./useDesktop";

import { api } from "./desktop";
import { Switch } from "./common";
export function Models(ui: DesktopUI & { empty: React.ReactNode }) {
  const [probe, set] = useState(false),
    [term, search] = useState("");
  const list = ui.directory.filter((m) =>
    (m.Source.Label + " " + m.ID).toLowerCase().includes(term.toLowerCase()),
  );
  return (
    <>
      <div className="sources">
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
        <article className="library">
          <div className="row">
            <Search />
            <input
              placeholder="搜索账号或模型 ID"
              value={term}
              onChange={(e) => search(e.target.value)}
            />
            <button onClick={() => ui.nav(1)}>同步来源</button>
          </div>
          <p>
            共 {list.length} 项 · 关闭后统一网关不再转发，独立线路不受影响。
          </p>
          {!ui.directory.length && (
            <p>请到供应商展开账号，点击「同步模型」。</p>
          )}
          {list.map((m) => (
            <div key={m.ID} className="row key">
              <div className="grow" style={{ overflowWrap: "anywhere" }}>
                <b>{m.Name}</b>
                <small>
                  {m.Source.Label} · {m.ID}
                </small>
              </div>
              {!!m.Context && <small>{m.Context / 1000}K</small>}
              <button
                title="复制统一模型 ID"
                onClick={() => ui.run(() => ui.copy(m.ID), "已复制模型 ID")}
              >
                <Copy />
              </button>
              <Switch
                label={"发布 " + m.ID}
                on={!m.Hidden}
                toggle={() => ui.run(() => api().SetVisible(m.ID, m.Hidden))}
              />
            </div>
          ))}
        </article>
      )}
    </>
  );
}
function Discovery(ui: DesktopUI & { empty: React.ReactNode }) {
  const { rows, query, search, catalog, busy, refreshModels } = ui;
  const [closed, fold] = useState<Record<number, boolean>>({});
  const [marks, mark] = useState(readMarks);
  const [tab, filter] = useState("全部");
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
                  else fold((prev) => ({ ...prev, [p.ID]: !prev[p.ID] }));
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
