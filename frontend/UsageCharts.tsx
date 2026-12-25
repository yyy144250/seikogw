import { useState } from "react";
import { clientName, fmt, usd } from "./activity";
import {
  type Usage,
  type Slice,
  money,
  tokens,
  ratio,
  short,
  when,
} from "./usageFacts";
import "./styles/portfolio.css";
const measures = ["Token", "费用", "请求", "异常"];
function amount(m: string, r: Usage) {
  return m === "Token"
    ? r.Input + r.Output
    : m === "费用"
      ? r.Cost
      : m === "请求"
        ? r.Requests
        : r.Issues;
}
export function Trend({
  series,
  open,
}: {
  series: Slice[];
  open: (s: Slice) => void;
}) {
  const [m, pick] = useState("Token");
  const [active, hover] = useState<Slice>();
  const peak = Math.max(...series.map((r) => amount(m, r)));
  const label = (s: Slice) =>
    m === "费用" ? money(s) : m === "Token" ? tokens(s) : fmt(amount(m, s));
  return (
    <div className="usageTrend">
      <div className="row">
        <h2 className="grow">使用趋势</h2>
        <div className="sources segments">
          {measures.map((key) => (
            <button
              key={key}
              aria-pressed={key === m}
              onClick={() => pick(key)}
            >
              {key}
            </button>
          ))}
        </div>
      </div>
      <small>
        {active && series.includes(active)
          ? when(active.From) +
            " – " +
            when(active.Until) +
            " · " +
            label(active) +
            " · " +
            active.Requests +
            " 次请求"
          : "点击时间段查看对应请求 · 空缺表示无记录或未上报"}
      </small>
      <div className="plot">
        <div className="axis">
          <span>{m === "费用" ? usd(peak) : short(peak)}</span>
          <span>0</span>
        </div>
        <div className="columns" onMouseLeave={() => hover(undefined)}>
          {series.map((s) => (
            <button
              key={s.From}
              aria-label={when(s.From) + " · " + label(s)}
              title={when(s.From) + " · " + label(s)}
              disabled={!s.Requests}
              onClick={() => open(s)}
              onMouseEnter={() => hover(s)}
              onFocus={() => hover(s)}
              onBlur={() => hover(undefined)}
            >
              <i
                style={{
                  height: (peak ? (amount(m, s) * 100) / peak : 0) + "%",
                }}
              />
            </button>
          ))}
        </div>
      </div>
      <div className="axisDates">
        {series
          .filter(
            (s, i) =>
              i === 0 ||
              i === series.length - 1 ||
              (series.length > 4 && i === Math.floor(series.length / 2)),
          )
          .map((s) => (
            <small key={s.From}>{when(s.From)}</small>
          ))}
      </div>
    </div>
  );
}
export function Rankings({
  items,
  open,
  dim,
  total,
  names,
}: {
  items: Slice[];
  open: (s: Slice) => void;
  dim: string;
  total: number;
  names?: Map<number, string>;
}) {
  const [expanded, toggle] = useState(false);
  const label = (s: Slice) =>
    dim === "Client"
      ? clientName(s.Key)
      : dim === "Line"
        ? s.Label.replace(
            /^-?\d+/,
            (x) => names?.get(+x) || (+x === -2 ? "订阅" : "供应商 #" + x),
          )
        : s.Label || "未知";
  return (
    <div>
      {items.slice(0, expanded ? items.length : 5).map((s) => (
        <button key={s.Key} className="rankRow" onClick={() => open(s)}>
          <div>
            <b>{label(s)}</b>
            <small>
              {fmt(s.Requests)} 次 · {money(s)} · 异常 {s.Issues}
            </small>
            <i
              style={{
                width: total ? (100 * (s.Input + s.Output)) / total + "%" : "0",
              }}
            />
          </div>
          <div>
            <b>{tokens(s)}</b>
            <small>
              {s.Known ? ratio(s.Input + s.Output, total) : "未计量"}
            </small>
          </div>
        </button>
      ))}
      {!items.length && <p>暂无可归属记录</p>}
      {items.length > 5 && (
        <button className="bare" onClick={() => toggle(!expanded)}>
          {expanded ? "收起" : "展开 " + items.length + " 项"}
        </button>
      )}
    </div>
  );
}
