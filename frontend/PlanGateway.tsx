import { sourceKey } from "./modelSources";
import { PlanQuota } from "./PlanQuota";
import { logo } from "./common";
import { useState } from "react";
import { api, type PlanModel } from "./desktop";
import type { DesktopUI } from "./useDesktop";

export function PlanGateway({
  plans: accounts,
  planError: failed,
  refreshSource,
  sourceStatus,
  state,
  run,
  busy,
  running,
  port,
  nav,
}: DesktopUI) {
  const [catalog, show] = useState<{ id: string; models: PlanModel[] }>();
  const [remove, confirm] = useState("");
  const [visible, reveal] = useState(false);
  function authorize(id = "") {
    run(async () => {
      show(undefined);
      confirm("");
      await api().AuthorizePlan(id);
      if (id) refreshSource(0, 0, id);
    }, "订阅已授权");
  }
  return (
    <article className="sourceUsage planSources">
      <div className="row providerActions">
        <h2 className="grow">{logo("https://api.openai.com")} ChatGPT 订阅</h2>
        {accounts.length > 0 && (
          <button onClick={() => reveal(!visible)}>
            {visible ? "隐藏邮箱" : "显示邮箱"}
          </button>
        )}
        <button
          className="providerLink"
          disabled={busy || failed}
          onClick={() => authorize()}
        >
          使用 ChatGPT 登录
        </button>
      </div>
      <div className="planNotes">
        <small>
          与本机 Codex 分开授权，使用所选账号的订阅额度。请在 3
          分钟内完成浏览器登录，凭证以明文保存在本机用户目录。
        </small>
        <details>
          <summary>订阅额度与协议限制</summary>
          <small>
            余额以官方账号为准。请求失败时不会转用 API 密钥。支持流式 Responses
            和 Chat 文本、函数工具。Chat 不接受输出上限。
          </small>
        </details>
      </div>
      {failed && (
        <p role="alert" className="providerWarning">
          无法加载授权记录，请检查 plans.json。
        </p>
      )}
      {running && (
        <button className="providerLink" onClick={() => nav(3)}>
          {state?.PlanID ? "查看订阅网关" : "切换前请先停止当前网关"}
        </button>
      )}
      {accounts.map(({ ID, Email, AccountRef, Health }) => {
        const sync = sourceStatus[sourceKey({ Provider: 0, Key: 0, Plan: ID })];
        return (
          <div className="planAccount" key={ID}>
            <div className="row">
              <div className="grow">
                <b>
                  {Email
                    ? visible
                      ? Email
                      : Email.slice(0, 1) + "•••@•••"
                    : "ChatGPT"}{" "}
                  · {ID.slice(0, 8)}
                  {state?.PlanID === ID && " · 使用中 · " + state.Model}
                </b>
                <small>
                  {Health} · 授权编号 {AccountRef.slice(0, 8)}
                  {sync?.state === "ready" && " · 模型目录已同步"}
                  {sync?.state === "loading" && " · 正在同步模型"}
                </small>
              </div>
              <div className="row providerActions">
                <button
                  disabled={busy}
                  onClick={() => {
                    refreshSource(0, 0, ID);
                    nav(2);
                  }}
                >
                  刷新模型
                </button>
                <button
                  disabled={busy || running}
                  aria-expanded={!running && catalog?.id === ID}
                  onClick={() => {
                    if (catalog?.id === ID) return show(undefined);
                    run(async () => {
                      show(undefined);
                      show({ id: ID, models: await api().PlanModels(ID) });
                    });
                  }}
                >
                  {!running && catalog?.id === ID ? "收起模型" : "单模型启动…"}
                </button>
                <button
                  disabled={busy || state?.PlanID === ID}
                  onClick={() => authorize(ID)}
                >
                  重新授权
                </button>
                <button
                  className="providerRemove"
                  disabled={busy || state?.PlanID === ID}
                  onClick={() => confirm(ID)}
                >
                  撤销
                </button>
              </div>
            </div>
            {sync?.state === "failed" && (
              <small className="providerWarning">{sync.message}</small>
            )}
            {remove === ID && (
              <div className="row providerActions planRevoke">
                <span className="grow">撤销此授权并移除本机记录？</span>
                <button onClick={() => confirm("")}>取消</button>
                <button
                  className="providerRemove"
                  disabled={busy || state?.PlanID === ID}
                  onClick={() =>
                    run(async () => {
                      await api().RevokePlan(ID);
                      confirm("");
                      show(undefined);
                    }, "已撤销授权")
                  }
                >
                  确认撤销
                </button>
              </div>
            )}
            <PlanQuota id={ID} />
            {!running &&
              catalog?.id === ID &&
              (!catalog.models.length ? (
                <p>此授权没有可见模型。</p>
              ) : (
                catalog.models.map((m) => (
                  <div key={m.Slug} className="row agentBox">
                    <div className="grow">
                      <b>{m.display_name || m.Slug}</b>
                      <small>{m.Slug}</small>
                    </div>
                    <button
                      disabled={busy}
                      onClick={() =>
                        run(async () => {
                          await api().StartPlan(ID, m.Slug, Number(port));
                          nav(3);
                        }, "订阅网关已启动")
                      }
                    >
                      启动网关 · {port}
                    </button>
                  </div>
                ))
              ))}
          </div>
        );
      })}
    </article>
  );
}
