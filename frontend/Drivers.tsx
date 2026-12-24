import { api } from "./desktop";
import {
  useReport,
  useView,
  Sample,
  Figures,
  bounds,
  type Range,
} from "./Explore";
import { money, ratio, when, type Usage } from "./usageFacts";
import { usd, fmt } from "./activity";
type Comparison = {
  Volume: number;
  Average: number;
  Delta: number;
  Other: number;
  Remaining: number;
  Groups: { Name: string; Delta: number; Before: Usage; After: Usage }[];
};
export type DriversReport = {
  Current: Usage;
  Previous: Usage;
  Model: Comparison;
  Project: Comparison;
  Hints:
    { Title: string; Advice: string; IDs: string[]; Count: number }[] | null;
};
const sign = (n: number) => (n > 0 ? "+" : n < 0 ? "−" : "") + usd(Math.abs(n));
export const mean = (sum: number, n: number) =>
  n ? fmt(Math.round(sum / n)) : "—";
function Contributions({ label, c }: { label: string; c: Comparison }) {
  return (
    <article>
      <h2>{label} · 已计价差额</h2>
      {c.Groups.map((g) => (
        <div className="ledger" key={g.Name}>
          <div className="grow">
            <b>{g.Name || "未知"}</b>
            <small>
              {money(g.Before)} → {money(g.After)} · {g.Before.Requests} →{" "}
              {g.After.Requests} 次
            </small>
          </div>
          <b>{g.Before.Priced || g.After.Priced ? sign(g.Delta) : "未计价"}</b>
        </div>
      ))}
      {!c.Groups.length && <small>两期均无记录</small>}
      {Math.abs(c.Remaining) > 1e-8 && <small>其余 {sign(c.Remaining)}</small>}
    </article>
  );
}
export function Drivers({
  query,
  stamp,
}: {
  query: Range & { Project: string };
  stamp: number;
}) {
  const [custom, change] = useView("costRange", {
    enabled: false,
    start: "",
    end: "",
  });
  const { From, Until } = query;
  const from = new Date(From),
    end = new Date(Until);
  const previous = new Date(from);
  if (from.getHours() === 0 && end.getHours() === 0)
    previous.setDate(
      previous.getDate() - Math.round((Until - From) / 86400000),
    );
  else previous.setTime(From - (Until - From));
  const ref = custom.enabled
    ? bounds({ ...custom, period: "自定义" })
    : { From: +previous, Until: From };
  const { data: r, notice } = useReport(
    [query, ref, stamp],
    () => api().Drivers(query, ref.From, ref.Until),
    ref.From < ref.Until && ref.Until <= From && Until > From,
  );
  const rows: Record<string, (u: Usage) => string> = {
    请求数: (u) => fmt(u.Requests),
    平均输入: (u) => mean(u.Input, u.Known),
    平均输出: (u) => mean(u.Output, u.Known),
    平均推理: (u) => mean(u.Reasoning, u.ReasoningKnown),
    "缓存读取 / 全部已知输入": (u) =>
      u.ReadReported ? ratio(u.Cached, u.Input) : "—",
    缓存上报覆盖: (u) => ratio(u.ReadReported, u.Known),
    "上游额外尝试 / 回退": (u) => u.Retries + " / " + u.Fallbacks,
    "受限 429 / 失败（含生成限制）": (u) => u.Limited + " / " + u.FailedCalls,
    "计量 / 计价覆盖": (u) =>
      ratio(u.Known, u.Requests) + " / " + ratio(u.Priced, u.Requests),
    单次计价均值: (u) => (u.Priced ? usd(u.Cost / u.Priced) : "—"),
  };
  const both = !!r?.Previous.Priced && !!r.Current.Priced;
  return (
    <>
      <div className="row">
        <button onClick={() => change({ ...custom, enabled: !custom.enabled })}>
          {custom.enabled ? "改用前一周期" : "自选对照期"}
        </button>
        {custom.enabled ? (
          <>
            <input
              aria-label="对照起始"
              type="date"
              value={custom.start}
              onChange={(e) => change({ ...custom, start: e.target.value })}
            />
            至
            <input
              aria-label="对照截止"
              type="date"
              value={custom.end}
              onChange={(e) => change({ ...custom, end: e.target.value })}
            />
          </>
        ) : (
          <small>
            对照期 {when(ref.From)} – {when(ref.Until - 1)}
          </small>
        )}
        <small>对照期需早于当前周期</small>
      </div>
      {notice}
      {r && (
        <>
          <article>
            <Figures
              items={[
                ["上一期", money(r.Previous), r.Previous.Priced + " 次计价"],
                ["本期", money(r.Current), r.Current.Priced + " 次计价"],
                ["已计价差额", both ? sign(r.Model.Delta) : "不可比"],
                [
                  "未计价",
                  r.Current.Requests - r.Current.Priced + " 次",
                  "含订阅 " + r.Current.Subscription + " 次",
                ],
              ]}
            />
            <div className="ledger">
              {both ? (
                <>
                  <b>计价次数变化 {sign(r.Model.Volume)}</b>
                  <b>单次均价变化 {sign(r.Model.Average)}</b>
                  <small>
                    次数差 × 上期均价，加上均价差 ×
                    本期计价次数。仅拆解已计价估算，不代表实际账单。
                  </small>
                </>
              ) : (
                <small>
                  至少一期缺少计价，无法拆分。已计价部分的单边变动{" "}
                  {r.Current.Priced || r.Previous.Priced
                    ? sign(r.Model.Other)
                    : "—"}
                  。
                </small>
              )}
            </div>
          </article>
          <div className="splitGrid">
            <article>
              <h2>用量变化</h2>
              <div className="pair">
                <small>指标</small>
                <small>对照期</small>
                <small>本期</small>
              </div>
              {Object.entries(rows).map(([k, f]) => (
                <div
                  key={k}
                  className={
                    "pair" + (f(r.Previous) !== f(r.Current) ? " changed" : "")
                  }
                >
                  <span>{k}</span>
                  <span>{f(r.Previous)}</span>
                  <span>{f(r.Current)}</span>
                </div>
              ))}
              <small>平均值只含该项已上报样本。当前周期可能尚未结束。</small>
            </article>
            <article>
              <h2>优化线索</h2>
              <small>同一请求可能对应多条线索，不重复计算费用。</small>
              {!r.Hints?.length && <p>暂无可核实的线索。</p>}
              {r.Hints?.map((h) => (
                <details key={h.Title} className="issueRow">
                  <summary>
                    <div>{h.Title}</div>
                    {h.Count} 次
                  </summary>
                  <div className="evidence">
                    <small>{h.Advice}</small>
                    <div className="row">
                      {Array.from(new Set(h.IDs)).map((id) => (
                        <Sample id={id} key={id} />
                      ))}
                    </div>
                  </div>
                </details>
              ))}
            </article>
          </div>
          <small>
            按不同维度解释同一笔变化，请勿相加。分组差额仅计算有价格的部分，单边缺失不能推断实际涨跌。
          </small>
          <div className="splitGrid">
            <Contributions label="模型" c={r.Model} />
            <Contributions label="项目" c={r.Project} />
          </div>
        </>
      )}
    </>
  );
}
