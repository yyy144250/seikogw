import { sourceKey } from "./modelSources";
import { PlanQuota } from "./PlanQuota";
import { accountUsage } from "./usageStats";
import type { Call } from "./history";
import { useState } from "react";
import { api, type PlanModel } from "./desktop";
import type { DesktopUI } from "./useDesktop";

export function PlanGateway({
  calls,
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
}: DesktopUI & { calls?: Call[] }) {
  const [catalog, show] = useState<{ id: string; models: PlanModel[] }>();
  const [remove, confirm] = useState("");
  const [visible, reveal] = useState(false);
  function catalogHealth(id: string, fallback: string) {
    const status = sourceStatus[sourceKey({ Provider: 0, Key: 0, Plan: id })];
    if (status?.state === "failed") return status.message;
    if (status?.state === "ready") return "模型目录已同步";
    return fallback;
  }
  function authorize(id = "") {
    run(async () => {
      show(undefined);
      confirm("");
      await api().AuthorizePlan(id);
      if (id) refreshSource(0, 0, id);
    }, "订阅已授权");
  }
  return (
    <article className="sourceUsage">
      <div className="row">
        <h2 className="grow">ChatGPT 订阅</h2>
        {accounts.length > 0 && (
          <button onClick={() => reveal(!visible)}>
            {visible ? "隐藏邮箱" : "显示邮箱"}
          </button>
        )}
        <button disabled={busy || failed} onClick={() => authorize()}>
          使用 ChatGPT 登录
        </button>
      </div>
      <p>
        在浏览器单独授权给 SeikoGW，3
        分钟内完成。授权凭证明文保存在本机用户目录。本机 Codex
        登录与此授权相互独立。
      </p>
      <small>
        支持流式 Responses 和 Chat 文本、函数工具。Chat
        不接受输出上限。请求会使用所选账号的订阅额度，失败时不会转用 API 密钥。
      </small>
      {failed && <p role="alert">无法加载授权记录，请检查 plans.json。</p>}
      {running && (
        <button onClick={() => nav(3)}>
          {state?.PlanID ? "查看订阅网关" : "切换前请先停止当前网关"}
        </button>
      )}
      {accounts.map(({ ID, Email, AccountRef, Health }) => (
        <div className="agentBox" key={ID}>
          <div className="row">
            <b className="grow">
              {Email
                ? visible
                  ? Email
                  : Email.slice(0, 1) + "•••@•••"
                : "ChatGPT"}{" "}
              · {ID.slice(0, 8)}
              {state?.PlanID === ID && " · 使用中 · " + state.Model}
            </b>
            <button
              disabled={busy || state?.PlanID === ID}
              onClick={() => authorize(ID)}
            >
              重新授权
            </button>
            <button
              disabled={busy || state?.PlanID === ID}
              onClick={() => confirm(ID)}
            >
              撤销
            </button>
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
              onClick={() =>
                run(async () => {
                  show(undefined);
                  show({ id: ID, models: await api().PlanModels(ID) });
                })
              }
            >
              单模型启动…
            </button>
          </div>
          <small>
            {catalogHealth(ID, Health)} · 授权编号 {AccountRef.slice(0, 8)} ·
            订阅余额以官方账号为准
          </small>
          <PlanQuota key={ID} id={ID} />
          {remove === ID && (
            <div className="row">
              <span className="grow">撤销此授权并移除本机记录？</span>
              <button onClick={() => confirm("")}>取消</button>
              <button
                disabled={busy}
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
      ))}
    </article>
  );
}
