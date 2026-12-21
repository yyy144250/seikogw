import { useState } from "react";
import { ChevronDown, RefreshCw, Search, Copy, Cpu } from "lucide-react";
import { logo } from "./common";
import { Probe } from "./Probe";
import { ModelEvidence, useEvidence } from "./ModelEvidence";
import type { DesktopUI } from "./useDesktop";

export function Models(ui: DesktopUI & { empty: React.ReactNode }) {
  const { rows, query, search, catalog, busy, refreshModels } = ui;
  const [closed, fold] = useState<Record<number, boolean>>({});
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
      {rows.map((p) => {
        const models = catalog(p.ID);
        const pending =
          p.Keys.some((k) => k.Source === "pending") &&
          !p.Keys.some((k) => k.Enabled && k.Source !== "pending");
        const matches = models?.filter((m) =>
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
                  <Cpu />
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
