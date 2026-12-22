import { PlanGateway } from "./PlanGateway";
import { NativeModels } from "./NativeModels";
import { SubscriptionCard } from "./SubscriptionCard";
import { CodeBuddyQuota } from "./CodeBuddyQuota";
import { buddyURL } from "./common";
import { summarize, accountUsage } from "./usageStats";
import type { Call } from "./history";
import { useEffect } from "react";
import { useState } from "react";
import { api } from "./desktop";
import { Switch, logo } from "./common";
import type { DesktopUI } from "./useDesktop";
export function Accounts(ui: DesktopUI) {
  const [calls, setCalls] = useState<Call[]>();
  const [failed, error] = useState(false);
  useEffect(() => {
    let active = true;
    api()
      .History()
      .then((r) => {
        if (active) {
          error(false);
          setCalls(r ?? []);
        }
      })
      .catch(() => {
        if (active) error(true);
      });
    return () => {
      active = false;
    };
  }, [ui.state]);
  const { rows, state, run, busy, choose, port, running } = ui;
  const [lists, set] = useState<Record<number, string[]>>({});
  return (
    <>
      <PlanGateway {...ui} calls={calls} />
      <SubscriptionCard {...ui} />
      {ui.subscription?.Identity?.Type === "chatgpt" && (
        <article>
          <details>
            <summary>订阅模型 · 启动 Codex CLI</summary>
            <NativeModels ui={ui} />
          </details>
        </article>
      )}
      <div className="usageHeading">
        <h2>网关用量</h2>
        <small>
          按供应商汇总最近 1,000
          条网关记录。密钥名称是本地备注，统计不代表订阅余额。
        </small>
      </div>
      {!rows.length && <p>添加供应商后即可查看 API 和企业网关用量。</p>}
      {rows.map((p) => {
        const buddy = p.URL.replace(/\/+$/, "") === buddyURL;
        const enterprise =
          buddy || new URL(p.URL).hostname === "tokenlink.woa.com";
        const records = calls?.filter((c) => c.Provider === p.ID) ?? [];
        const stats = summarize(records);
        return (
          <article className="sourceUsage" key={p.ID}>
            <div className="row">
              {logo(p.URL)}
              <b className="grow">
                {p.Name} · {enterprise ? "企业网关" : "API"} · {p.Keys.length}{" "}
                把密钥 {!p.Enabled && " · 已停用"}
              </b>
              <button
                onClick={() => {
                  choose(p.ID);
                  ui.go(1);
                }}
              >
                管理密钥
              </button>
            </div>
            <p>
              {failed
                ? "网关记录读取失败"
                : !calls
                  ? "读取中…"
                  : records.length +
                    " 次请求 · " +
                    (stats.known
                      ? (stats.input + stats.output).toLocaleString()
                      : "—") +
                    " 已报告 Token · " +
                    (stats.priced
                      ? "已计价部分估算 $" + stats.cost.toFixed(4)
                      : "暂无计价")}
            </p>
            {buddy && <CodeBuddyQuota />}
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
                        {accountUsage(calls, "api", p.ID + "/" + k.ID)}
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
                          "已锁定密钥并启动网关",
                        )
                      }
                    >
                      仅用此密钥启动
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
        );
      })}
    </>
  );
}
