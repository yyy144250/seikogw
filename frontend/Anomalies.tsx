import { auditOutcome, findings, type Density } from "./anomaly";
import type { Call } from "./history";
export function Anomalies({
  rows,
  density,
  names,
  open,
}: {
  rows: Call[];
  density?: Density;
  names: Map<number, string>;
  open: (id: string) => void;
}) {
  const checked = rows.filter((r) => r.Audit);
  const alerts = findings(checked, density);
  const counts = new Map<string, number>();
  for (const r of checked) {
    const label = auditOutcome(r);
    counts.set(label, (counts.get(label) ?? 0) + 1);
  }
  return (
    <article className="runPanel">
      <h2>上游异常核对</h2>
      <p>
        当前筛选页 · 已检查 {checked.length} 次请求 ·{" "}
        {checked.filter((r) => r.Audit?.Reported).length} 次可核对模型名 ·{" "}
        {alerts.length} 次需关注
        <small>{Array.from(counts, ([k, v]) => k + " " + v).join(" · ")}</small>
      </p>
      <small>
        版本别名、分词差异、图片和隐式上下文都可能影响结果。这里无法验证实际运行的模型，也不会自动切换线路或发起测试。
      </small>
      <details>
        <summary>查看检测规则</summary>
        <p>
          本地按 o200k_base 核对不超过 128 KiB 的纯文本请求。参考至少 1,024
          Token、上报多出至少 50% 和 1,024 Token
          时提示。跳过工具、多模态、会话续接及自定义驱动。
          核对原始响应的模型名与用量字段。对至少 4
          KiB、无工具定义和工具结果的请求，限响应完成且用途及账号可核实。在同设备、供应商、来源、账号标识、目标模型、用途、客户端、入口和出站协议下，跨页取所选日期及快照内严格更早的最多
          20 条适配后大小相差 10% 以内的记录。至少 8 条且每字节输入 Token
          达中位数 2 倍、超出估算至少 1,024 Token
          时提示。本页筛选只影响展示。历史记录缺少检测字段时跳过。失败或取消时仍保留收到的计量疑点。
        </p>
      </details>
      {!checked.length ? (
        <p>暂无可核对的新请求。</p>
      ) : !alerts.length ? (
        <p>当前样本未触发规则。</p>
      ) : (
        alerts.slice(0, 50).map(({ row: r, signals }) => (
          <div key={r.ID} className="row key">
            <div className="grow">
              <b>
                {names.get(r.Provider) || r.SourceKind || "上游"} ·{" "}
                {r.Upstream || r.Model}
              </b>
              <small>
                {new Date(r.At).toLocaleString()} · {auditOutcome(r)} ·{" "}
                {signals.join(" · ")}
              </small>
            </div>
            <button onClick={() => open(r.ID)}>查看请求</button>
          </div>
        ))
      )}
      {alerts.length > 50 && <small>仅列出最近 50 条，可缩小时间范围。</small>}
    </article>
  );
}
