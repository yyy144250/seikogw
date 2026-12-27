// Totals.tsx：按当前筛选汇总请求数、Token 和费用，缺用量或单价时单独标出。
import type { Call } from "./history";
import { summarize, performanceSummary, highlights } from "./usageStats";
const fmt = (n: number) => n.toLocaleString();
const money = (n: number) => "$" + n.toFixed(6);
const pct = (n: number, d: number) =>
  d ? ((100 * n) / d).toFixed(1) + "%" : "—";
export function Totals({
  open,
  status,
  rows,
  names,
  local,
}: {
  open: (id: string) => void;
  status: (code: number) => void;
  rows: Call[];
  names: Map<number, string>;
  local: boolean;
}) {
  if (!rows.length)
    return (
      <article>
        <h2>当前范围暂无记录</h2>
        <p>
          {local
            ? "导入 Codex 用量文件，或调整筛选条件。"
            : "检查时间和搜索条件，或通过网关发送一次请求。"}
        </p>
      </article>
    );
  const s = summarize(rows);
  const perf = performanceSummary(rows);
  const duration = (n?: number) =>
    n == null
      ? "—"
      : n < 1000
        ? Math.round(n) + " ms"
        : (n / 1000).toFixed(2) + " s";
  const max = Math.max(1, ...s.series.map(([, b]) => b.input + b.output));
  const metrics = [
    ["记录", fmt(rows.length)],
    ["已报告 Token", s.known ? fmt(s.input + s.output) : "—"],
    ["缓存占输入", pct(s.cache, s.input)],
    ["推理占输出", pct(s.reason, s.output)],
    ["已计价估算", s.priced ? money(s.cost) : "—"],
  ];
  return (
    <article className="insights">
      <div className="numbers">
        {metrics.map(([label, value]) => (
          <div key={label}>
            {label}
            <b>{value}</b>
          </div>
        ))}
      </div>
      {!local && (
        <>
          <div className="numbers healthMetrics">
            <div>
              请求成功率<b>{pct(perf.success, rows.length)}</b>
            </div>
            <div>
              首段中位数<b>{duration(perf.first)}</b>
            </div>
            <div>
              总耗时 P95<b>{duration(perf.p95)}</b>
            </div>
            <div>
              额外尝试<b>{fmt(perf.retries)}</b>
            </div>
            <div>
              会话<b>{fmt(perf.sessions)}</b>
            </div>
          </div>
          <div className="row healthLinks">
            <small className="grow">耗时统计仅含成功且有测量值的请求</small>
            {perf.failures.map(([code, n]) => (
              <button key={code} onClick={() => status(code)}>
                {code} · {n} 条 ›
              </button>
            ))}
          </div>
        </>
      )}
      {!local && (
        <div className="row healthLinks usageHighlights">
          {highlights(rows).map(({ label, value, id }) => (
            <button key={label} onClick={() => open(id)}>
              {label} · {value} ›
            </button>
          ))}
        </div>
      )}
      {!!s.known && (
        <>
          <div className="row">
            <b className="grow">Token 走势</b>
            <small>
              输入 {fmt(s.input)} · 含缓存 {fmt(s.cache)}
            </small>
            <small>
              输出 {fmt(s.output)} · 含推理 {fmt(s.reason)}
            </small>
          </div>
          <div className="spark">
            {s.series.map(([at, b]) => (
              <div
                key={at}
                title={
                  new Date(at).toLocaleString() +
                  " · " +
                  b.count +
                  " 条 · 输入 " +
                  fmt(b.input) +
                  " · 输出 " +
                  fmt(b.output)
                }
              >
                <i style={{ height: (b.output / max) * 100 + "%" }} />
                <i style={{ height: (b.input / max) * 100 + "%" }} />
              </div>
            ))}
          </div>
          <div className="row">
            <small className="grow">
              最近 {s.series.length} 个有用量的{s.hourly ? "小时" : "日期"} ·
              蓝色输入 / 青色输出
            </small>
            <small>
              {new Date(s.series[0][0]).toLocaleString()} —{" "}
              {new Date(s.series.at(-1)![0]).toLocaleString()}
            </small>
          </div>
        </>
      )}
      <details open={s.models.length <= 6}>
        <summary>模型分布 · {s.models.length} 项</summary>
        <table>
          <thead>
            <tr>
              {[
                "模型 / 来源",
                "记录",
                "Token",
                "占比",
                "缓存占输入",
                "估算费用",
              ].map((t) => (
                <th key={t}>{t}</th>
              ))}
            </tr>
          </thead>
          <tbody>
            {s.models.map((g) => (
              <tr key={JSON.stringify([g.provider, g.model])}>
                <td>
                  <b>{g.model}</b>
                  <small>
                    {local
                      ? "本地 Codex"
                      : names.get(g.provider) ||
                        (g.provider ? "供应商 #" + g.provider : "未选中上游")}
                  </small>
                </td>
                <td>{g.count}</td>
                <td>{g.known ? fmt(g.input + g.output) : "—"}</td>
                <td>
                  {g.known ? pct(g.input + g.output, s.input + s.output) : "—"}
                </td>
                <td>{pct(g.cache, g.input)}</td>
                <td>{g.priced ? money(g.cost) : "—"}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </details>
      <small>
        用量未知 {rows.length - s.known} 条 · 已计价 {s.priced}{" "}
        条。缓存与推理子项缺失按 0 计。仅按最终响应估算，未计价不代表免费。
      </small>
    </article>
  );
}
