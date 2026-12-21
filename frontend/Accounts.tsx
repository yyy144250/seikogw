import { useState } from "react";
import { api } from "./desktop";
import { Switch, logo } from "./common";
import type { DesktopUI } from "./useDesktop";
export function Accounts({
  rows,
  state,
  run,
  busy,
  choose,
  nav,
  port,
  running,
}: DesktopUI) {
  const [lists, set] = useState<Record<number, string[]>>({});
  return (
    <>
      <p>
        每把 API Key
        对应一个账号。指定账号启动后，网关只用它的额度，停用该账号会暂停转发。
      </p>
      {!rows.length && <button onClick={() => nav(1)}>添加供应商</button>}
      {rows.map((p) => (
        <article key={p.ID}>
          <div className="row">
            {logo(p.URL)}
            <b className="grow">
              {p.Name} · {p.Keys.length} 个账号 {!p.Enabled && " · 已停用"}
            </b>
            <button
              onClick={() => {
                choose(p.ID);
                nav(1);
              }}
            >
              管理密钥
            </button>
          </div>
          {p.Keys.map((k) => {
            const ready = p.Enabled && k.Enabled && k.Source !== "pending";
            return (
              <div key={k.ID}>
                <div className="row key">
                  <div className="grow">
                    <b>{k.Name}</b>
                    <small style={{ display: "block" }}>
                      #{k.ID} ·{" "}
                      {k.Source === "local"
                        ? "本地密钥"
                        : k.Source === "env"
                          ? "环境变量"
                          : "待补填"}{" "}
                      {state?.Account === k.ID &&
                        (state.Active ? " · 正在使用" : " · 已暂停")}
                    </small>
                  </div>
                  <button
                    disabled={busy || !ready}
                    onClick={() =>
                      run(async () => {
                        const list = await api().AccountModels(p.ID, k.ID);
                        set((prev) => ({ ...prev, [k.ID]: list ?? [] }));
                      })
                    }
                  >
                    查询模型
                  </button>
                  <button
                    disabled={busy || !ready || running}
                    onClick={() =>
                      run(
                        () => api().StartAccount(p.ID, k.ID, Number(port)),
                        "已锁定账号并启动网关",
                      )
                    }
                  >
                    仅用此账号启动
                  </button>
                  <Switch
                    label={"启停 " + k.Name}
                    on={k.Enabled}
                    toggle={() => {
                      if (!busy)
                        run(() => api().Toggle(p.ID, k.ID, !k.Enabled));
                    }}
                  />
                </div>
                {lists[k.ID] && (
                  <details>
                    <summary>上次查询 · {lists[k.ID].length} 个模型</summary>
                    <p style={{ overflowWrap: "anywhere" }}>
                      {lists[k.ID].join(" · ")}
                    </p>
                  </details>
                )}
              </div>
            );
          })}
        </article>
      ))}
    </>
  );
}
