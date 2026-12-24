import { useState, useEffect } from "react";
import { api } from "./desktop";
import { amount, subtotal, daysAgo, type Totals } from "./costChange";
type Change = {
  Before: Totals;
  After: Totals;
  Delta: number;
  Volume: number;
  Average: number;
};
export type Comparison = Change & {
  Groups: (Change & { Name: string })[];
  Remaining: number;
};
const dimensions = {
  model: "模型",
  client: "客户端",
  project: "项目",
  session: "会话",
};
function Line({ label, c }: { label: string; c: Change }) {
  const { Before: a, After: b } = c;
  return (
    <tr>
      <td>{label}</td>
      <td>{subtotal(a)}</td>
      <td>{subtotal(b)}</td>
      <td>{a.Priced || b.Priced ? amount(c.Delta, true) : "—"}</td>
      <td>
        {a.Priced}/{a.Requests} → {b.Priced}/{b.Requests}
      </td>
    </tr>
  );
}
export function CostComparison() {
  const [before, start] = useState(() => daysAgo(2)),
    [after, end] = useState(() => daysAgo(1)),
    [dimension, group] = useState("model");
  const [result, set] = useState<{
    key: string;
    data?: Comparison;
    error?: string;
  }>();
  const key = [before, after, dimension].join("/");
  const valid = before && after && before < after && after <= daysAgo(0);
  useEffect(() => {
    if (!valid) return;
    let active = true;
    api()
      .CompareUsage(before, after, dimension)
      .then((data) => {
        if (active) set({ key, data });
      })
      .catch((e) => {
        if (active) set({ key, error: String(e) });
      });
    return () => {
      active = false;
    };
  }, [before, after, dimension, key, valid]);
  const current = result?.key === key ? result : undefined;
  const data = current?.data;
  return (
    <article className="runPanel">
      <h2>桌面网关 · 已计价费用变化</h2>
      <p>
        按 UTC
        自然日比较本机保存的全部记录，今天的数据仍在累积。订阅、未计价请求和仅中转的请求不计入美元估算。
      </p>
      <div className="row" style={{ flexWrap: "wrap" }}>
        <label className="grow">
          基准日
          <input
            type="date"
            value={before}
            max={after}
            onChange={(e) => start(e.target.value)}
          />
        </label>
        <label className="grow">
          对比日
          <input
            type="date"
            value={after}
            min={before}
            max={daysAgo(0)}
            onChange={(e) => end(e.target.value)}
          />
        </label>
        {Object.entries(dimensions).map(([id, name]) => (
          <button
            key={id}
            aria-pressed={dimension === id}
            onClick={() => group(id)}
          >
            {name}
          </button>
        ))}
      </div>
      {!valid ? (
        <p>请先选择较早的基准日，再选择不晚于今天的对比日。</p>
      ) : !data ? (
        <p>{current?.error || "读取中…"}</p>
      ) : !data.Groups.length ? (
        <p>这两天没有可统计的网关请求。</p>
      ) : (
        <>
          {data.Before.Priced && data.After.Priced ? (
            <p>
              已计价小计变化 <b>{amount(data.Delta, true)}</b> ·
              按基准日均价计算，请求数量变化贡献 {amount(data.Volume, true)}
              ，单次均价变化贡献 {amount(data.Average, true)}
              。模型组合和计价覆盖率都会影响均价。
            </p>
          ) : (
            <p>
              至少一天没有计价记录，暂不拆分数量与均价影响。无计价不代表免费。
            </p>
          )}
          <div className="offlineTable">
            <table>
              <thead>
                <tr>
                  <th>按小计变化幅度排序 · 前 12 项</th>
                  <th>基准日</th>
                  <th>对比日</th>
                  <th>小计变化</th>
                  <th>已计价 / 总请求</th>
                </tr>
              </thead>
              <tbody>
                {data.Groups.map((c) => (
                  <Line key={c.Name} label={c.Name} c={c} />
                ))}
                <Line label="全部合计" c={data} />
              </tbody>
            </table>
          </div>
          <small>
            两日订阅请求 {data.Before.Subscription} → {data.After.Subscription}{" "}
            次
            {Math.abs(data.Remaining) > 1e-9
              ? " · 未列出分组的合计变化 " + amount(data.Remaining, true)
              : ""}
          </small>
        </>
      )}
    </article>
  );
}
