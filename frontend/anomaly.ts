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
export function findings(rows: Call[]) {
  const samples = new Map<string, Call[]>();
  const alerts: { row: Call; signals: string[] }[] = [];
  for (const r of [...rows].sort((a, b) => a.At - b.At)) {
    const a = r.Audit;
    if (!a || r.Status < 200 || r.Status >= 300 || r.Failure) continue;
    const signals: string[] = [];
    signals.push(...auditSignals(a));
    // Compare similarly sized inputs with the same route and client.
    const size = r.Adapted?.Total ?? 0;
    if (
      size >= 4096 &&
      r.Known &&
      r.Input > 0 &&
      !a.Invalid &&
      !a.TotalMismatch &&
      !r.Adapted?.Tools &&
      !r.Adapted?.Results
    ) {
      const key = JSON.stringify([
        r.Provider,
        r.AccountRef,
        r.Upstream || r.Model,
        r.Client,
        r.Protocol,
        r.Path,
      ]);
      const history = samples.get(key) ?? [];
      const ratios = history
        .filter(
          (x) => x.At < r.At && Math.abs(x.Adapted!.Total - size) <= size * 0.1,
        )
        .slice(-20)
        .map((x) => x.Input / x.Adapted!.Total)
        .sort((a, b) => a - b);
      if (ratios.length >= 8) {
        const median =
          (ratios[Math.floor((ratios.length - 1) / 2)] +
            ratios[Math.floor(ratios.length / 2)]) /
          2;
        const ratio = r.Input / size / median;
        if (ratio >= 2 && r.Input - size * median >= 1024)
          signals.push(
            "输入 Token 密度为此前 " +
              ratios.length +
              " 条相近请求中位数的 " +
              ratio.toFixed(1) +
              " 倍",
          );
      }
      history.push(r);
      samples.set(key, history);
    }
    if (signals.length) alerts.push({ row: r, signals });
  }
  return alerts.reverse();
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
