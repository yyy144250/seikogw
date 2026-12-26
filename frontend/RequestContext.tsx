import {
  buckets,
  differentClassification,
  type RecordedShape,
} from "./contextShape";
import { recorded, jsonSize } from "./contextMetrics";
import { ContextBar, dominantLabel } from "./ContextStrip";

export function RequestContext({
  inbound,
  adapted,
}: {
  inbound?: RecordedShape;
  adapted?: RecordedShape;
}) {
  const chart = recorded(inbound);
  if (!chart || !inbound)
    return <small>缺少有效的入口 JSON 结构，无法拆分这次请求。</small>;
  const output = recorded(adapted) && adapted;
  return (
    <div className="requestContext">
      <div className="row">
        <b className="grow">{dominantLabel(chart)}</b>
        <span>入口共 {jsonSize(chart.total)}</span>
      </div>
      <ContextBar chart={chart} />
      <table aria-label="请求结构字节数">
        <thead>
          <tr>
            <th scope="col">组成</th>
            <th scope="col">入口占比</th>
            <th scope="col">入口字节</th>
            <th scope="col">适配后字节</th>
          </tr>
        </thead>
        <tbody>
          {chart.rows.map(({ key, percent, bytes }) => (
            <tr key={key}>
              <th scope="row">
                <i aria-hidden data-part={key} />
                {buckets[key]}
              </th>
              <td>{percent}</td>
              <td>{bytes.toLocaleString()}</td>
              <td>{output?.[key].toLocaleString() ?? "—"}</td>
            </tr>
          ))}
          <tr>
            <th scope="row">合计</th>
            <td>100%</td>
            <td>{chart.total.toLocaleString()}</td>
            <td>{output?.Total.toLocaleString() ?? "—"}</td>
          </tr>
        </tbody>
      </table>
      <small>
        {differentClassification(inbound, output)
          ? "入口和适配后的分类版本不同，消息和工具结果不能直接比较。"
          : !inbound.Version && "旧记录可能把命令和补丁结果计入消息。"}
        适配后仅统计协议转换时的 JSON，后续发包大小可能变化。缺失数据用 — 表示。
      </small>
    </div>
  );
}
