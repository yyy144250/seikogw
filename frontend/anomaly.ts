import type { Call } from "./history";
type Counter = { Field: string; Value: number; Limit: number };
export type Audit = {
  TextTokens?: number;
  TextGap?: Counter;
  Detail?: Counter;
  Total?: Counter;
  Reported: boolean;
  Different: boolean;
  Changed: boolean;
  Invalid: boolean;
  TotalMismatch: boolean;
};
export type Density = Record<string, { Samples: number; Ratio: number }>;
export function auditOutcome(row: Call) {
  if (row.Outcome === "canceled") return "取消";
  if (
    [
      "truncated",
      "context_limit",
      "filtered",
      "refused",
      "incomplete",
    ].includes(row.Generation ?? "")
  )
    return "生成受限";
  if (row.Outcome === "failure") return "明确失败";
  if (!row.StreamEnd) return "旧版证据";
  if (row.StreamEnd === "missing") return "流缺结束";
  if (row.Outcome === "success") return "响应完成";
  return "未确认";
}
export function findings(rows: Call[], density?: Density) {
  const alerts: { row: Call; signals: string[] }[] = [];
  for (const row of rows) {
    if (!row.Audit) continue;
    const signals = auditSignals(row.Audit);
    const match = density?.[row.ID];
    if (match && auditOutcome(row) === "响应完成")
      signals.push(
        "输入 Token 密度为此前 " +
          match.Samples +
          " 条相近请求中位数的 " +
          match.Ratio.toFixed(1) +
          " 倍",
      );
    if (signals.length) alerts.push({ row, signals });
  }
  return alerts;
}
export function auditSignals(a: Audit) {
  const signals: string[] = [];
  if (a.TextGap)
    signals.push(
      "输入上报 " +
        a.TextGap.Value +
        "，本地纯文本参考 " +
        a.TextGap.Limit +
        "（o200k_base）",
    );
  if (a.Invalid)
    signals.push(
      a.Detail
        ? a.Detail.Field +
            " 上报 " +
            a.Detail.Value +
            (a.Detail.Value < 0 ? "，应为非负数" : "，上限 " + a.Detail.Limit)
        : "用量为负或子项超过总量",
    );
  if (a.TotalMismatch)
    signals.push(
      a.Total
        ? "总 Token 上报 " + a.Total.Value + "，输入输出合计 " + a.Total.Limit
        : "总 Token 与输入输出之和不符",
    );
  if (a.Changed) signals.push("同次响应出现多个模型名");
  if (a.Different) signals.push("返回模型名与路由目标不一致");
  return signals;
}
