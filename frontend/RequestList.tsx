// RequestList.tsx：列出单次请求的模型、状态、用量、重试和费用。
import { WireTrace } from "./WireTrace";
import { auditSignals } from "./anomaly";
import { useState } from "react";
import type { Call } from "./history";
const money = (v: number) => "$" + v.toFixed(6);
const fmt = (n: number) => n.toLocaleString();
export function RequestList({
  hasEvents,
  rows,
  search,
}: {
  hasEvents: boolean;
  rows: Call[];
  search: (q: string) => void;
}) {
  const [limit, more] = useState(100);
  return (
    <article>
      <h2>请求记录</h2>
      {!rows.length && (
        <p>
          {hasEvents
            ? "没有匹配的记录"
            : "通过网关发送一次请求后，这里会显示真实记录。不会保存提示词和模型回复。"}
        </p>
      )}
      {rows.slice(0, limit).map((r) => (
        <details key={r.ID}>
          <summary className="requestHead">
            <time>{new Date(r.At).toLocaleString()}</time>
            <b title={r.Model}>{r.Model}</b>
            {r.Path === "local" ? (
              <span className="ok">本地</span>
            ) : (
              <span className={r.Status >= 400 ? "bad" : "ok"}>{r.Status}</span>
            )}
            <span>{r.Known ? fmt(r.Input + r.Output) + " tok" : "未知"}</span>
            <span>
              {r.Path !== "local"
                ? fmt(Math.round(r.DurationMS)) + " ms"
                : "本地快照"}
            </span>
          </summary>
          {!!r.Audit?.TextTokens && <p>本地纯文本参考 {fmt(r.Audit.TextTokens)} Token · o200k_base，不含消息包装和隐藏指令</p>}
          {r.Audit && auditSignals(r.Audit).map(signal => (
            <p key={signal} className="bad">上游待核对 · {signal}</p>
          ))}
          {r.Known && (
            <div className="numbers breakdown">
              <div>
                输入<b>{fmt(r.Input)}</b>
              </div>
              <div>
                缓存读取<b>{r.CacheReported || r.Cached>0 ? fmt(r.Cached) : "未报告"}</b>
              </div>
              <div>
                缓存写入<b>{r.CacheWrite == null ? "未报告" : fmt(r.CacheWrite)}</b>
              </div>
              <div>
                缓存占比
                <b>
                  {r.Input && (r.CacheReported || r.Cached>0)
                    ? ((100 * r.Cached) / r.Input).toFixed(2) + "%"
                    : "—"}
                </b>
              </div>
              <div>
                其余输入<b>{fmt(Math.max(0, r.Input - r.Cached - (r.CacheWrite??0)))}</b>
              </div>
              <div>
                输出<b>{fmt(r.Output)}</b>
              </div>
              <div>
                其中推理<b>{r.ReasoningReported || r.Reasoning > 0 ? fmt(r.Reasoning) : "未报告"}</b>
              </div>
            </div>
          )}
          {r.Path !== "local" && (
            <p>
              {r.Path}
              {r.Protocol && r.Protocol !== r.Path ? " → " + r.Protocol : ""} ·
              {r.Provider === -2
                ? "ChatGPT 订阅"
                : r.Attempts
                  ? "上游 #" + r.Provider
                  : "未调用上游"}{" "}
              {r.Upstream} · 尝试 {r.Attempts} 次 · 首段{" "}
              {r.FirstMS ? r.FirstMS.toFixed(1) + " ms" : "—"}
            </p>
          )}
          {r.Wire && <WireTrace wire={r.Wire} />}
          {!!r.Route?.length && (
            <details>
              <summary>路由过程 · 数字越小越优先，同级按权重轮询</summary>
              {r.Route.map((v, i) => (
                <p key={i}>
                  {i + 1}. {v.Model} · 账号 {v.Account.slice(0, 8)} · 优先级{" "}
                  {v.Priority} · 权重 {v.Weight} ·{" "}
                  {v.Status ? "HTTP " + v.Status : "未收到响应"}
                </p>
              ))}
            </details>
          )}
          {r.Failure && <p className="bad">{r.Failure}</p>}
          <p>
            {r.Known
              ? "缓存计入输入，推理计入输出。"
              : "用量未知。"}{" "}
            {!!r.OmittedTools && (
              <strong>
                Chat 转换省略 {r.OmittedTools} 个不兼容的可选工具。{" "}
              </strong>
            )}
            {r.Priced
              ? money(r.Cost) +
                "　单价 " +
                [r.Price.Input, r.Price.Cache, r.Price.Output].join(" / ")
              : "未计价"}
          </p>
          {!!r.Requested?.length && (
            <p>模型请求调用 · {r.Requested.map((t) => t.Name).join("、")}</p>
          )}
          {!!r.Tools?.length && (
            <p>
              上下文中的工具结果 {r.Tools.length} 条 ·{" "}
              {r.Tools.map((t) => t.Name + " (" + t.Bytes + " B)").join("，")}
            </p>
          )}
          {r.Growth !== 0 && (
            <p>
              相对上次输入 {r.Growth > 0 ? "+" : ""}
              {fmt(r.Growth)} Token
            </p>
          )}
          {r.Repeats > 0 && (
            <p>疑似重复执行 {r.Repeats} 次，检查是否反复读取未变化的内容。</p>
          )}
          <small>{r.ID}</small>
          {r.Session && (
            <button onClick={() => search(r.Session)}>
              查看同一会话 · {r.Session.slice(0, 8)}
            </button>
          )}
        </details>
      ))}
      {rows.length > limit && (
        <button onClick={() => more(limit + 100)}>
          加载更多 · 剩余 {rows.length - limit} 条
        </button>
      )}
    </article>
  );
}
