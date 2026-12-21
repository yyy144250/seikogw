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
      {rows.slice(0, 100).map((r) => (
        <details key={r.ID}>
          <summary>
            <time>{new Date(r.At).toLocaleString()}</time>
            <b>{r.Model}</b>
            {r.Path === "local" ? (
              <span className="ok">本地</span>
            ) : (
              <span className={r.Status >= 400 ? "bad" : "ok"}>{r.Status}</span>
            )}
            　{r.Known ? fmt(r.Input + r.Output) + " tok" : "未知"}　
            {r.Path !== "local" && r.DurationMS.toFixed(0) + " ms"}
          </summary>
          {r.Path !== "local" && (
            <p>
              {r.Path} · 上游 #{r.Provider} {r.Upstream} · 尝试 {r.Attempts} 次
              · 首段 {r.FirstMS ? r.FirstMS.toFixed(1) + " ms" : "—"}
            </p>
          )}
          <p>
            {r.Known
              ? "输入 " +
                r.Input +
                "（缓存 " +
                r.Cached +
                "） · 输出 " +
                r.Output +
                "（推理 " +
                r.Reasoning +
                "）"
              : "用量未知"}{" "}
            ·{" "}
            {r.Priced
              ? money(r.Cost) +
                "　单价 " +
                [r.Price.Input, r.Price.Cache, r.Price.Output].join(" / ")
              : "未计价"}
          </p>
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
      {rows.length > 100 && <p>明细展示前 100 条，使用筛选查看其余记录。</p>}
    </article>
  );
}
