// CostBreakdown.tsx：把一个会话的费用拆成输入、缓存和输出，便于找出高成本轮次。
import { SessionLink } from "./SessionLink";
import { sessionCosts } from "./sessionCosts";
import type { Call } from "./history";
export function SessionCosts({
  names,
  rows,
  open,
}: {
  names: Map<number, string>;
  rows: Call[];
  open: (id: string) => void;
}) {
  const { delta, comparable, top, routes } = sessionCosts(rows);
  if (!rows.length) return null;
  return (
    <article className="insights">
      <div className="row">
        <h2 className="grow">缓存与会话成本 · 本页筛选</h2>
        <b>
          {comparable
            ? (delta < 0 ? "读取差价 −" : "读取差价") +
              " $" +
              Math.abs(delta).toFixed(6)
            : "缺少可比报价或可靠缓存数据"}
        </b>
      </div>
      <p>
        {comparable} / {rows.length}{" "}
        条可比较。按请求时的普通输入价格与缓存价格之差测算，缓存单价为 0
        时按零计算。不含写入附加费，不代表账单节省。跳过订阅、中转、缓存未报告和用量字段矛盾的记录。
      </p>
      {routes.length > 0 && (
        <details>
          <summary>按供应商与模型查看缓存读取差价 · {routes.length} 项</summary>
          <div className="offlineTable">
            <table>
              <thead>
                <tr>
                  <th>供应商 / 模型</th>
                  <th>可比请求</th>
                  <th>缓存读取 Token</th>
                  <th>占输入</th>
                  <th>读取差价（美元）</th>
                </tr>
              </thead>
              <tbody>
                {routes.map((g) => (
                  <tr key={g.key}>
                    <td>
                      {names.get(g.provider) || "#" + g.provider} · {g.model}
                    </td>
                    <td>{g.requests}</td>
                    <td>{g.cached.toLocaleString()}</td>
                    <td>
                      {g.input
                        ? ((100 * g.cached) / g.input).toFixed(1) + "%"
                        : "—"}
                    </td>
                    <td>{g.delta.toFixed(6)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </details>
      )}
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
              <SessionLink id={g.request} label="查看完整会话" />
              <button onClick={() => open(g.id)}>检查上下文</button>
            </div>
          ))}
        </>
      )}
    </article>
  );
}
