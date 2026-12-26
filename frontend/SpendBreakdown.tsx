import { fmt, usd } from "./activity";
import { SessionSample } from "./SessionFindings";
import {
  spendingLabels,
  leaders,
  type Spend,
  type Carriage,
} from "./sessionSpend";

export function SessionSpend({
  rows,
  carriage: c,
  focusedCarry,
  ...scope
}: {
  rows: Spend[];
  carriage?: Carriage;
  focusedCarry: boolean;
  session: string;
  snapshot: number;
}) {
  const { token, cost } = leaders(rows);
  return (
    <>
      <details className="sessionFindings">
        <summary>
          消耗去向 ·{" "}
          {token
            ? spendingLabels[token.Kind] +
              "上报 " +
              fmt(token.Totals.Input + token.Totals.Output) +
              " tok"
            : "计量未知"}
          {cost
            ? " · " +
              spendingLabels[cost.Kind] +
              "已计价 " +
              usd(cost.Totals.Cost)
            : ""}
        </summary>
        <small>
          先分出失败或受限、取消，再按用途分其余请求。每条只计一次，缓存读取包含在输入内。
        </small>
        {rows.map(({ Kind: k, Totals: t, Cache: b, PeakID, CostID }) => (
          <div key={k} className="row">
            <div className="grow">
              <b>
                {spendingLabels[k]} · {fmt(t.Requests)} 次
              </b>
              <small>
                {t.Known ? fmt(t.Input + t.Output) + " tok" : "计量未知"} ·{" "}
                {b.Samples
                  ? "缓存读取 " +
                    fmt(b.Read) +
                    " tok（" +
                    b.Samples +
                    " 次上报）"
                  : "缓存读取未知"}
                {b.Conflicts ? " · 缓存冲突 " + b.Conflicts + " 次" : ""}
              </small>
              <small>
                {t.Priced
                  ? usd(t.Cost) + " 估算（" + t.Priced + " 次）"
                  : "无已计价记录"}{" "}
                · 订阅 {t.Subscription} 次 · 缺计量 {t.Requests - t.Known} 次
              </small>
              {k === "failure" && (
                <small>失败也可能计费，先检查停止原因。</small>
              )}
              {k === "auxiliary" && (
                <small>检查标题、建议、审查或子 Agent 是否按预期触发。</small>
              )}
            </div>
            {(PeakID || CostID) && (
              <div className="spendLinks">
                {PeakID && (
                  <SessionSample {...scope} id={PeakID}>
                    {PeakID === CostID ? "用量与费用最高" : "用量最高"}
                  </SessionSample>
                )}
                {CostID && CostID !== PeakID && (
                  <SessionSample {...scope} id={CostID}>
                    费用最高
                  </SessionSample>
                )}
              </div>
            )}
          </div>
        ))}
      </details>
      {c && !!(c.Count || c.Partial) && (
        <details className="sessionFindings">
          <summary>
            重复携带工具结果 · {fmt(c.Count)} 次
            {c.Bytes ? " · 可核对 " + fmt(c.Bytes) + " B" : ""}
            {c.Partial ? "（记录不全）" : ""}
          </summary>
          <small>
            同一调用编号和结果摘要在不同请求中出现。首次之后按请求计数。可能是历史上下文，不能据此判断重复执行或能节省多少费用。
          </small>
          {!!c.Unknown && (
            <small>{c.Unknown} 次缺少一致的字节数，未计入体积。</small>
          )}
          {c.Partial && <small>部分结果未记录完整，最多跟踪一万种组合。</small>}
          {!focusedCarry && !!c.FirstID && (
            <div className="row">
              <span className="grow">
                样本再次携带 {c.SampleCount} 次
                {c.SampleBytes ? "，累计 " + fmt(c.SampleBytes) + " B" : ""}
                。检查能否缩小下次日志读取范围。
              </span>
              <div className="spendLinks">
                <SessionSample {...scope} id={c.FirstID}>
                  首次携带
                </SessionSample>
                <SessionSample {...scope} id={c.RepeatID}>
                  最近携带
                </SessionSample>
              </div>
            </div>
          )}
        </details>
      )}
    </>
  );
}
