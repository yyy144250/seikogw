// SubscriptionCard.tsx：展示 Codex 登录身份和额度窗口，邮箱默认打码。
import { QuotaHint } from "./QuotaHint";
import { Eye, EyeOff, RefreshCw } from "lucide-react";
import type { DesktopUI } from "./useDesktop";
import { logo } from "./common";
import { periodName, identityLabel } from "./subscription";

export function SubscriptionCard({
  subscription: s,
  refreshSubscription,
  reading,
  accountError,
  masked,
  mask,
  forget,
}: DesktopUI) {
  const a = s?.Identity;
  const plan = a?.PlanType || s?.Limits?.PlanType;
  return (
    <article className="subscription">
      <div className="row">
        {logo("https://api.openai.com")}
        <div className="grow">
          <b>Codex 登录账号</b>
          <small>
            {s
              ? "本机 Codex · " + new Date(s.At).toLocaleString()
              : "点击查询本机 Codex 登录身份及 ChatGPT 额度，结果仅保留在本次应用内存中。"}
          </small>
        </div>
        {a?.Email && (
          <button
            aria-label={masked ? "显示邮箱" : "隐藏邮箱"}
            onClick={() => mask(!masked)}
          >
            {masked ? <Eye /> : <EyeOff />}
          </button>
        )}
        <button disabled={reading} onClick={refreshSubscription}>
          <RefreshCw className={reading ? "spin" : ""} />
          {reading ? "查询中…" : s ? "刷新" : "读取账号与额度"}
        </button>
      </div>
      {s && <QuotaHint snapshot={s} />}
      {accountError && (
        <p role="alert" className="error">
          {accountError}
        </p>
      )}
      {s && (
        <>
          <div className="row identity">
            <b>{identityLabel(s, masked)}</b>
            {a?.Type === "chatgpt" && (
              <span>
                ChatGPT{" "}
                {plan && plan !== "unknown"
                  ? plan.charAt(0).toUpperCase() + plan.slice(1)
                  : "· 套餐未知"}
              </span>
            )}
            {!masked && a?.WorkspaceName && <small>{a.WorkspaceName}</small>}
            {s.Resets != null && <small>可用重置卡 {s.Resets} 张</small>}
            <button disabled={reading} onClick={forget}>
              清除显示
            </button>
          </div>
          {!a && <p>请先在 Codex 登录，然后刷新。</p>}
          {a && a.Type !== "chatgpt" && (
            <p>此登录方式没有可查询的 ChatGPT 订阅窗口。</p>
          )}
          {a?.Type === "chatgpt" &&
            (s.Limits?.Primary || s.Limits?.Secondary ? (
              <div className="windows">
                {[s.Limits.Primary, s.Limits.Secondary].map((w, i) => {
                  if (!w) return null;
                  const name = periodName(
                    w.WindowDurationMins,
                    i ? "次额度窗口" : "主额度窗口",
                  );
                  const used = w.UsedPercent;
                  return (
                    <div key={i}>
                      <div className="row">
                        <b className="grow">{name}</b>
                        {used == null ? "用量未知" : "已用 " + used + "%"}
                      </div>
                      {used != null && (
                        <progress
                          max="100"
                          value={used}
                          aria-label={name + "已用比例"}
                        />
                      )}
                      <small>
                        {w.ResetsAt
                          ? w.ResetsAt * 1000 <= Date.now()
                            ? "已过重置时间，请刷新"
                            : "重置于 " +
                              new Date(w.ResetsAt * 1000).toLocaleString()
                          : "重置时间未知"}
                      </small>
                    </div>
                  );
                })}
              </div>
            ) : (
              <p>暂未取得订阅额度，请稍后刷新。</p>
            ))}
        </>
      )}
    </article>
  );
}
