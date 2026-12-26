import { GrowthTrail } from "./GrowthTrail";
import { SessionSample } from "./SessionFindings";
import { purposeName } from "./purpose";
import { buckets, diff } from "./contextShape";
import { jsonSize } from "./contextMetrics";
import { parts } from "./growthPlot";
import {
  gapReason,
  selectedPair,
  type GrowthChange,
  type GrowthPage,
  type GrowthPoint,
} from "./sessionGrowth";
import "./styles/growthDetail.css";

function describe(change: GrowthChange) {
  if (change.Delta === 0) return "入口 JSON 总大小没变";
  const part = parts.find((k) => k.toLowerCase() === change.Part);
  const rise = change.Delta > 0;
  return (
    "入口 JSON " +
    (rise ? "增加 " : "减少 ") +
    jsonSize(Math.abs(change.Delta)) +
    "，" +
    (part ? buckets[part] + (rise ? "增长最多" : "减少最多") : "多项变化并列")
  );
}

function requestLabel(p: GrowthPoint) {
  const result =
    p.Outcome === "success"
      ? "成功"
      : p.Outcome === "failure"
        ? "失败"
        : p.Outcome === "canceled"
          ? "取消"
          : "未确认";
  return purposeName(p.Purpose) + " · " + result;
}

export function GrowthDetail({
  session,
  snapshot,
  page,
  index,
}: {
  session: string;
  snapshot: number;
  page: GrowthPage;
  index: number;
}) {
  const { point, previous } = selectedPair(page, index);
  const before = previous?.Shape,
    after = point.Shape,
    change = point.Change;
  return (
    <section className="growthDetail" aria-label="前后请求对照">
      <b aria-live="polite">
        {point.Change ? describe(point.Change) : gapReason(point.Gap)}
      </b>
      <div className="growthPair">
        {[previous, point].map(
          (p) =>
            p && (
              <div key={p.ID}>
                <div className="growthNav">
                  <strong>
                    第 {p.Index} 次 · {requestLabel(p)}
                  </strong>
                  <SessionSample secondary {...{ session, snapshot }} id={p.ID}>
                    {p === point ? "查看这次" : "查看上次"}
                  </SessionSample>
                </div>
                <span>入口 {p.Shape ? jsonSize(p.Shape.Total) : "未记录"}</span>
                <span>
                  输入{" "}
                  {p.Input == null
                    ? "未知"
                    : p.Input.toLocaleString() + " Token"}{" "}
                  · 缓存读取{" "}
                  {p.Cached == null
                    ? "未知"
                    : p.Cached.toLocaleString() + " Token"}
                </span>
              </div>
            ),
        )}
      </div>
      {change && before && after && (
        <details className="requestContext">
          <summary>查看各部分增减（字节）</summary>
          <table aria-label="两次请求的入口字节变化">
            <thead>
              <tr>
                <th scope="col">组成</th>
                <th scope="col">上次</th>
                <th scope="col">这次</th>
                <th scope="col">变化</th>
              </tr>
            </thead>
            <tbody>
              {([...parts, "Total"] as const).map((k) => (
                <tr
                  key={k}
                  className={
                    k.toLowerCase() === change.Part ? "growthLeader" : undefined
                  }
                >
                  <th scope="row">
                    {k !== "Total" && <i aria-hidden data-part={k} />}
                    {buckets[k]}
                  </th>
                  <td>{before[k].toLocaleString()}</td>
                  <td>{after[k].toLocaleString()}</td>
                  <td>{diff(before[k], after[k])}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </details>
      )}
      {point.HasTools ? (
        <GrowthTrail session={session} snapshot={snapshot} id={point.ID} />
      ) : (
        !!after?.Results && (
          <small>记录里有工具结果字节数，缺少可用于追踪的工具标识。</small>
        )
      )}
    </section>
  );
}
