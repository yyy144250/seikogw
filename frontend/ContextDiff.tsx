import { recorded } from "./contextMetrics";
import { useState } from "react";
import type { Call } from "./history";
import {
  buckets,
  previous,
  partDiff,
  differentClassification,
  type Shape,
} from "./contextShape";
const describe = (r: Call) =>
  new Date(r.At).toLocaleString() + " · " + r.Model + " · " + r.ID.slice(0, 8);
export function ContextDiff({ rows }: { rows: Call[] }) {
  const [id, select] = useState("");
  const choices = rows.filter((r) => recorded(r.Inbound));
  const r = choices.find((r) => r.ID === id) ?? choices[0];
  if (!r?.Inbound)
    return (
      <article>
        <h2>请求结构</h2>
        <p>当前范围没有结构数据。新版网关仅统计不超过 2 MiB 的新请求。</p>
      </article>
    );
  const source = r.Inbound;
  const prev = previous(rows, r);
  const before = recorded(prev?.Inbound) && prev?.Inbound;
  const after = recorded(r.Adapted) && r.Adapted;
  return (
    <article className="runPanel">
      <h2>请求结构 · JSON 字节</h2>
      <select
        aria-label="选择请求"
        value={r.ID}
        onChange={(e) => select(e.target.value)}
      >
        {choices.map((x) => (
          <option key={x.ID} value={x.ID}>
            {describe(x)}
          </option>
        ))}
      </select>
      <p>
        {r.Path} → {r.Protocol || "未转发"} · {r.Upstream || r.Model}
      </p>
      <div className="offlineTable">
        <table>
          <thead>
            <tr>
              <th>组成</th>
              <th>上次入口</th>
              <th>本次入口</th>
              <th>入口变化</th>
              <th>协议适配后</th>
              <th>适配变化</th>
            </tr>
          </thead>
          <tbody>
            {(Object.keys(buckets) as (keyof Shape)[]).map((k) => {
              const a = before?.[k],
                b = source[k],
                c = after?.[k];
              return (
                <tr key={k}>
                  <td>
                    {buckets[k]}
                    {k !== "Total" && (
                      <div
                        style={{
                          marginTop: 5,
                          height: 4,
                          background: "var(--line)",
                          borderRadius: 3,
                        }}
                      >
                        <div
                          style={{
                            background: "#3868da",
                            width: (100 * b) / source.Total + "%",
                            height: "100%",
                            borderRadius: 3,
                          }}
                        />
                      </div>
                    )}
                  </td>
                  <td>{a?.toLocaleString() ?? "—"}</td>
                  <td>{b.toLocaleString()}</td>
                  <td>{partDiff(k, before, source)}</td>
                  <td>{c?.toLocaleString() ?? "—"}</td>
                  <td>{partDiff(k, source, after)}</td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
      <small>
        {(differentClassification(before, source) ||
          differentClassification(source, after)) &&
          "分类版本不同，消息和工具结果不计算跨版本差值。"}
        {prev && before
          ? "上次入口取自 " + describe(prev)
          : "当前筛选页内没有可确定的同会话前序请求"}
        。横条为入口字节占比，与 Token
        数不同。适配后统计不含供应商驱动后续修改。缺失或超过 2 MiB 的数据标为
        —。
      </small>
    </article>
  );
}
