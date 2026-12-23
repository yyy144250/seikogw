// ClientAccounts.tsx：为单个客户端锁定供应商和密钥，避免启动器走到其他账号。
import { useState } from "react";
import { api } from "./desktop";
import type { DesktopUI } from "./useDesktop";
import { logo } from "./common";

export function ClientAccounts({
  ui,
  client,
  launch,
}: {
  ui: DesktopUI;
  client: string;
  launch: boolean;
}) {
  const { rows, busy, run, running, port } = ui;
  const [catalog, set] = useState<{
    provider: number;
    key: number;
    models: string[];
  }>();
  const [query, search] = useState("");
  return (
    <details className="clientAccounts">
      <summary>为此终端单独指定 API 账号</summary>
      <small>
        使用所选账号的额度，可能产生费用。
        {running ? "其他客户端继续使用原线路。" : "同时启动该账号的本地网关。"}
      </small>
      {rows
        .filter((p) => p.Enabled)
        .flatMap((p) =>
          p.Keys.filter((k) => k.Enabled && k.Source !== "pending").map((k) => (
            <div key={p.ID + "/" + k.ID}>
              <div className="row">
                {logo(p.URL)}
                <b className="grow">
                  {p.Name} · {k.Name || "#" + k.ID}
                </b>
                <button
                  disabled={busy}
                  onClick={() =>
                    run(async () => {
                      set(undefined);
                      search("");
                      const models = await api().AccountModels(p.ID, k.ID);
                      set({ provider: p.ID, key: k.ID, models: models ?? [] });
                    })
                  }
                >
                  查看模型
                </button>
              </div>
              {catalog?.provider === p.ID && catalog.key === k.ID && (
                <>
                  <input
                    placeholder="搜索模型"
                    aria-label="搜索独立账号模型"
                    value={query}
                    onChange={(e) => search(e.target.value)}
                  />
                  <div className="clientModels">
                    {!catalog.models.length && (
                      <small>此账号没有返回模型</small>
                    )}
                    {catalog.models
                      .filter((m) =>
                        m.toLowerCase().includes(query.trim().toLowerCase()),
                      )
                      .map((m) => (
                        <div key={m} className="row">
                          <code className="grow">{m}</code>
                          <button
                            disabled={busy}
                            onClick={() =>
                              run(async () => {
                                if (!running)
                                  await api().StartAccount(
                                    p.ID,
                                    k.ID,
                                    Number(port),
                                  );
                                try {
                                  await api().ConnectAccount(
                                    client,
                                    m,
                                    p.ID,
                                    k.ID,
                                  );
                                } catch (e) {
                                  if (!running) await api().Stop();
                                  throw e;
                                }
                                if (launch) await api().OpenClient(client);
                              }, "已接入独立账号")
                            }
                          >
                            接入
                          </button>
                        </div>
                      ))}
                  </div>
                </>
              )}
            </div>
          )),
        )}
    </details>
  );
}
