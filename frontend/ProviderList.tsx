// ProviderList.tsx：展示已保存的 API 供应商、密钥开关和编辑入口。
import { KeyRound, ArrowRight, Plus, ChevronRight, Pencil } from "lucide-react";
import { api } from "./desktop";
import { CodeBuddyQuota } from "./CodeBuddyQuota";
import { Switch, logo, buddyURL } from "./common";
import { sourceKey } from "./modelSources";
import type { DesktopUI } from "./useDesktop";
import "./styles/providerList.css";

export function ProviderList({
  say,
  loadCatalog,
  refreshSource,
  sourceStatus,
  busy,
  rows,
  current,
  run,
  choose,
  nav,
  popup,
}: Pick<
  DesktopUI,
  | "loadCatalog"
  | "refreshSource"
  | "sourceStatus"
  | "say"
  | "busy"
  | "rows"
  | "current"
  | "run"
  | "choose"
  | "nav"
  | "popup"
>) {
  if (!rows.length) {
    return (
      <p className="providerEmpty">
        还没有 API 供应商。点右上角「添加供应商」，选择模板或填写服务地址。
      </p>
    );
  }
  return (
    <div className="stack providerList">
      {rows.map((p) => {
        const expanded = current === p;
        const keys = p.Keys.map((key) => {
          // A disabled or incomplete source may still have a previous sync status.
          const ready = p.Enabled && key.Enabled && key.Source !== "pending";
          const status = ready
            ? sourceStatus[sourceKey({ Provider: p.ID, Key: key.ID, Plan: "" })]
            : undefined;
          return {
            key,
            ready,
            warning: status?.state === "failed" ? status.message : "",
          };
        });
        const pending = keys.filter(
          ({ key }) => key.Source === "pending",
        ).length;
        const errors = keys.filter(({ warning }) => warning).length;
        return (
          <article key={p.ID} className="providerItem">
            <div className="row providerSummary">
              <button
                className="providerToggle"
                aria-expanded={expanded}
                onClick={() => choose(expanded ? 0 : p.ID)}
              >
                {logo(p.URL)}
                <span className="providerIdentity">
                  <b>{p.Name}</b>
                  <small title={p.URL}>
                    #{p.ID} · {p.URL}
                  </small>
                </span>
                <span className="providerCounts">
                  {keys.length} 把密钥
                  {!p.Enabled && <small>已停用</small>}
                  {!!pending && (
                    <small className="providerWarning">
                      {pending} 把待补填
                    </small>
                  )}
                  {!!errors && (
                    <small className="providerWarning">
                      同步异常 · {errors}
                    </small>
                  )}
                </span>
                <ChevronRight
                  className={expanded ? "down" : ""}
                  aria-hidden="true"
                />
              </button>
              <Switch
                label={"启停 " + p.Name}
                on={p.Enabled}
                toggle={() =>
                  run(
                    () => api().Toggle(p.ID, 0, !p.Enabled),
                    "已更新供应商状态",
                  )
                }
              />
            </div>
            {expanded && (
              <div className="providerDetail">
                {p.URL.replace(/\/+$/, "") === buddyURL && <CodeBuddyQuota />}
                {keys.map(({ key: k, ready, warning }) => (
                  <div className="providerKey" key={k.ID}>
                    <div className="row">
                      <KeyRound aria-hidden="true" />
                      <span className="grow">
                        <b>{k.Name}</b>
                        <small>
                          #{k.ID} ·{" "}
                          {k.Source === "env"
                            ? "环境变量"
                            : k.Source === "local"
                              ? "本地明文"
                              : "待补填"}
                        </small>
                      </span>
                      <div className="row providerActions">
                        {k.Source !== "env" && (
                          <button
                            disabled={busy}
                            onClick={() =>
                              popup(
                                k.Source === "local"
                                  ? "更新本地密钥"
                                  : "补填密钥",
                                k.Name,
                                String(k.ID),
                              )
                            }
                          >
                            {k.Source === "local" ? "更新" : "补填密钥"}
                          </button>
                        )}
                        <button
                          disabled={busy || !ready}
                          onClick={() => {
                            refreshSource(p.ID, k.ID, "");
                            nav(2);
                          }}
                        >
                          刷新模型
                        </button>
                        <button
                          className="providerRemove"
                          onClick={() =>
                            popup("移除密钥", k.Name, String(k.ID))
                          }
                        >
                          移除
                        </button>
                        <Switch
                          label={"启停 " + k.Name}
                          on={k.Enabled}
                          toggle={() =>
                            run(
                              () => api().Toggle(p.ID, k.ID, !k.Enabled),
                              "已更新密钥状态",
                            )
                          }
                        />
                      </div>
                    </div>
                    {warning && (
                      <small className="providerWarning">{warning}</small>
                    )}
                  </div>
                ))}
                {!keys.length && <p>还没有密钥。仅本地免密服务可直接使用。</p>}
                <div className="row providerActions providerTools">
                  <button onClick={() => popup("添加密钥")}>
                    <Plus />
                    添加密钥
                  </button>
                  <button onClick={() => popup("编辑供应商", p.Name, p.URL)}>
                    <Pencil />
                    编辑
                  </button>
                  <button
                    className="providerRemove"
                    onClick={() => popup("删除供应商", p.Name, "0")}
                  >
                    删除
                  </button>
                  <div className="grow" />
                  <button
                    disabled={busy || !p.Enabled}
                    onClick={() =>
                      run(async () => {
                        const count = await loadCatalog(p.ID);
                        say("连接正常 · " + count + " 个模型");
                      })
                    }
                  >
                    测试连接
                  </button>
                  <button
                    className="providerLink"
                    disabled={busy || !p.Enabled}
                    onClick={() => nav(2)}
                  >
                    查看模型
                    <ArrowRight />
                  </button>
                </div>
              </div>
            )}
          </article>
        );
      })}
    </div>
  );
}
