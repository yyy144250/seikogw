import type { Activity } from "./activity";
import type { Billing } from "./SessionBilling";

export const spendingLabels = {
  failure: "失败或受限",
  canceled: "取消",
  auxiliary: "辅助调用",
  ordinary: "普通调用",
  unknown: "用途未知",
};

export type Spend = {
  Kind: keyof typeof spendingLabels;
  Totals: Activity["Totals"];
  Cache: Billing["Cache"];
  PeakID: string;
  CostID: string;
  PeakTokens: number;
  PeakCost: number;
};
export type Carriage = {
  Count: number;
  Unknown: number;
  Bytes: number;
  Partial: boolean;
  FirstID: string;
  RepeatID: string;
  SampleCount: number;
  SampleBytes: number;
};

const parts = {
  instructions: ["系统指令", "核对是否重复注入了规则"],
  tools: ["工具定义", "检查是否可以只加载当前需要的工具"],
  messages: ["消息", "检查是否反复附带长历史"],
  results: ["工具结果", "下次尝试限定日志行数或搜索范围"],
} as const;

export function changeHint(part: string, bytes: number, cache: boolean) {
  const fallback = cache
    ? "可核对前缀是否发生变化。"
    : "可对照前后请求中的历史消息和工具结果。";
  if (!bytes || !Object.hasOwn(parts, part)) return fallback;
  const [name, check] = parts[part as keyof typeof parts];
  return (
    "入口 JSON 中" +
    name +
    (bytes > 0 ? "增加" : "减少") +
    Math.abs(bytes).toLocaleString() +
    " B。" +
    check +
    "。" +
    (cache ? "大小变化无法证明缓存下降的原因。" : "字节差不能换算为 Token。")
  );
}
export function leaders(rows: Spend[]) {
  const token = rows.find((r) => r.Totals.Known > 0);
  const cost = rows
    .filter((r) => r.Totals.Priced > 0)
    .sort((x, y) => y.Totals.Cost - x.Totals.Cost)[0];
  return { token, cost };
}
