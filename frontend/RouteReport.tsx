import type { Call } from "./history";
import { performanceSummary, summarize } from "./usageStats";
export function RouteReport({
  rows,
  open,
}: {
  rows: Call[];
  open: (id: string) => void;
}) {
  const ids = [
    ...new Set(rows.map((r) => r.Model).filter((m) => m.startsWith("group/"))),
  ];
  return (
    <article className="insights">
      <h2>路由组表现</h2>
      {!ids.length && <p>当前范围内没有路由组请求。</p>}
      {ids.map((id) => {
        const calls = rows.filter((r) => r.Model === id),
          perf = performanceSummary(calls),
          s = summarize(calls);
        return (
          <div className="row" key={id}>
            <button onClick={() => open(id)}>{id}</button>
            <span>
              成功 {perf.success}/{calls.length}
            </span>
            <span>重试 {perf.retries} 次</span>
            <span>
              重试后成功{" "}
              {
                calls.filter(
                  (r) => r.Attempts > 1 && r.Status >= 200 && r.Status < 300,
                ).length
              }{" "}
              次
            </span>
            <span>
              {s.priced ? "$" + s.cost.toFixed(6) : "未计价"} · 已计价{" "}
              {s.priced}/{calls.length}
            </span>
          </div>
        );
      })}
      <small>只估算最终响应。订阅、缺少单价或用量的请求不计入费用。</small>
    </article>
  );
}
