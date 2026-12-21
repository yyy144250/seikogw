import type { Call } from "./history";
const money = (v: number) => "$" + v.toFixed(6);
const fmt = (n: number) => n.toLocaleString();
export function Totals({ rows }: { rows: Call[] }) {
  const sum = (f: (c: Call) => number) => rows.reduce((n, r) => n + f(r), 0);
  const priced = rows.filter((r) => r.Priced).length;
  const cost = sum((r) => r.Cost);
  const modelNames = [...new Set(rows.map((r) => r.Upstream || r.Model))];
  const bars = modelNames
    .map((n) => ({
      n,
      v: sum((r) =>
        (r.Upstream || r.Model) === n && r.Known ? r.Input + r.Output : 0,
      ),
    }))
    .sort((a, b) => b.v - a.v)
    .slice(0, 6);
  return (
    <article>
      <h2>筛选汇总</h2>{" "}
      <div className="numbers">
        <div>
          记录数<b>{rows.length}</b>
        </div>
        <div>
          已报告 Token
          <b>{fmt(sum((r) => (r.Known ? r.Input + r.Output : 0)))}</b>
        </div>
        <div>
          缓存命中 Token<b>{fmt(sum((r) => r.Cached))}</b>
        </div>
        <div>
          已计价估算<b>{priced ? money(cost) : "—"}</b>
        </div>
      </div>
      <small>
        已计价 {priced} 条 · 用量未知 {rows.filter((r) => !r.Known).length}{" "}
        条。按最终响应的用量和当时的线路单价估算，不含失败尝试的潜在费用。
      </small>
      {bars.map((b) => (
        <div className="row bar" key={b.n}>
          <span>{b.n}</span>
          <div className="grow">
            <div style={{ width: (100 * b.v) / (bars[0].v || 1) + "%" }} />
          </div>
          {fmt(b.v)}
        </div>
      ))}
    </article>
  );
}
