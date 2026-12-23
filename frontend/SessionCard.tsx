// SessionCard.tsx：展示单个会话的请求序列、上下文增长和费用小计。
import type { Call } from "./history";
const fmt = (n: number) => n.toLocaleString();
export function SessionCard({
  calls,
  open,
  chart,
}: {
  calls: Call[];
  open: () => void;
  chart: () => void;
}) {
  const latest = calls[0],
    first = calls[calls.length - 1];
  const sum = (f: (r: Call) => number) => calls.reduce((n, r) => n + f(r), 0);
  const input = sum((r) => r.Input),
    cached = sum((r) => r.Cached),
    output = sum((r) => r.Output);
  const models = [...new Set(calls.map((r) => r.Model))];
  return (
    <div className="sessionCard">
      <div className="row">
        <div className="grow">
          <b>{models.join(" · ")}</b>
          <small>
            {new Date(first.At).toLocaleString()}
            {calls.length > 1
              ? " — " + new Date(latest.At).toLocaleString()
              : ""}{" "}
            · {calls.length} 条 · 会话 {latest.Session.slice(0, 8)}
          </small>
        </div>
        <strong>{fmt(input + output)} Token</strong>
      </div>
      <div className="tokenLine" aria-label="未标记缓存的输入、缓存、输出">
        {[input - cached, cached, output].map((v, i) => (
          <i
            key={i}
            style={{ width: (100 * v) / (input + output || 1) + "%" }}
          />
        ))}
      </div>
      <div className="numbers">
        <div>
          输入合计<b>{fmt(input)}</b>
        </div>
        <div>
          其中缓存命中<b>{fmt(cached)}</b>
        </div>
        <div>
          输出合计<b>{fmt(output)}</b>
        </div>
        <div>
          其中推理<b>{fmt(sum((r) => r.Reasoning))}</b>
        </div>
      </div>
      <div className="row">
        <small className="grow">
          输入缓存占比 {input ? ((100 * cached) / input).toFixed(1) + "%" : "—"}{" "}
          ·{" "}
          {calls.length === 1
            ? "仅 1 个采样点，无法比较上下文增长。"
            : "峰值输入 " +
              fmt(Math.max(...calls.map((r) => r.Input))) +
              " Token"}
        </small>
        {calls.length > 1 && <button onClick={chart}>上下文趋势</button>}
        <button onClick={open}>查看明细</button>
      </div>
    </div>
  );
}
