// CostBreakdown.tsx：把一个会话的费用拆成输入、缓存和输出，便于找出高成本轮次。
import { sessionCosts } from "./sessionCosts";
import type { Call } from "./history";
export function SessionCosts({
  rows,
  open,
}: {
  rows: Call[];
  open: (id: string) => void;
}) {
  const { delta, comparable, top } = sessionCosts(rows);
  if (!rows.length) return null;
  return (
    <article className="insights">
      <div className="row">
        <h2 className="grow">缓存与会话成本</h2>
        <b>
          {comparable
            ? (delta < 0 ? "预计多付" : "预计节省") +
              " $" +
              Math.abs(delta).toFixed(6)
            : "缺少可比较的输入报价"}
        </b>
      </div>
      <p>
        {comparable} / {rows.length}{" "}
        条可比较。按请求时的普通输入价格与缓存价格之差测算，缓存单价为 0
        时按免费计算。未标明命中的输入也可能包含未上报的缓存。
      </p>
      {top.length > 0 && (
        <>
          <b>未标记缓存的输入最多的会话</b>
          {top.map((g) => (
            <div className="row key" key={g.id}>
              <div className="grow">
                <b>
                  {g.id.slice(0, 12)} · {(g.input - g.cached).toLocaleString()}{" "}
                  Token
                </b>
                <small style={{ display: "block" }}>
                  已报告 {g.count} 条 · 疑似重复工具执行 {g.repeat} 次 ·{" "}
                  {g.priced
                    ? "已计价 " + g.priced + " 条 $" + g.cost.toFixed(6)
                    : "未计价"}
                </small>
              </div>
              <button onClick={() => open(g.id)}>检查上下文</button>
            </div>
          ))}
        </>
      )}
    </article>
  );
}
