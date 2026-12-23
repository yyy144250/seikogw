// simulation.tsx：沿用历史 Token 数估算换模型后的费用。实际切换后用量可能变化。
import { useState } from "react";
import type { Call } from "./history";

// 仅比较同一批有原始价格的请求，绝不把缺失报价当作零成本。
export function Simulator({ rows }: { rows: Call[] }) {
  const [rates, set] = useState(["", "", ""]);
  const sample = rows.filter((r) => r.Known && r.Priced);
  const before = sample.reduce((v, r) => v + r.Cost, 0);
  const [input, cache, output] = rates.map(Number);
  const after = sample.reduce(
    (v, r) =>
      v +
      ((r.Input - r.Cached) * input + r.Cached * cache + r.Output * output) /
        1e6,
    0,
  );
  const ready =
    sample.length > 0 &&
    rates.every((v) => v !== "" && Number.isFinite(+v) && +v >= 0 && +v <= 1e6);
  const repeat = rows.reduce((v, r) => v + r.RepeatedBytes, 0);
  const large = rows.filter((r) => r.Growth >= 8192);
  return (
    <article>
      <h2>成本模拟</h2>
      <p>
        对当前筛选中已计价的 {sample.length}{" "}
        次请求重算。假定用量和缓存命中不变，仅比较单价，不代表真实节省。
      </p>
      <div className="row">
        {rates.map((v, i) => (
          <label style={{ width: "32%" }} key={i}>
            {["输入", "缓存命中", "输出"][i]} · $ / 百万
            <input
              type="number"
              min="0"
              step="any"
              style={{ width: "100%", marginTop: 6 }}
              placeholder="填写单价"
              value={v}
              onChange={(e) =>
                set(rates.map((old, j) => (j === i ? e.target.value : old)))
              }
            />
          </label>
        ))}
      </div>
      {ready ? (
        <div className="numbers">
          <div>
            原估算<b>${before.toFixed(6)}</b>
          </div>
          <div>
            新估算<b>${after.toFixed(6)}</b>
          </div>
          <div>
            {after <= before ? "理论节省" : "理论增加"}
            <b>${Math.abs(before - after).toFixed(6)}</b>
          </div>
        </div>
      ) : (
        <p>
          {!sample.length
            ? "先为别名线路配置价格并产生请求。"
            : "填全三个非负单价后自动计算。"}
        </p>
      )}
      {repeat > 0 && (
        <p>
          发现 {repeat.toLocaleString()} B
          疑似重复工具结果，建议先核对重复读取的必要性，再考虑更换模型。
        </p>
      )}
      {large.length > 0 && (
        <p>
          有 {large.length} 条请求输入增长至少 8,192
          Token。检查历史工具输出，适时压缩上下文。
        </p>
      )}
      {sample.length < rows.length && (
        <small>
          略过 {rows.length - sample.length}{" "}
          条未计价请求，请检查用量上报与别名价格。
        </small>
      )}
    </article>
  );
}
