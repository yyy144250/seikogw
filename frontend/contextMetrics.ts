import type { Shape } from "./contextShape";

type Sample = { ID: string; Shape: Shape };
type RepeatedResult = {
  Name: string;
  FirstID: string;
  RepeatID: string;
  Bytes: number;
  RepeatedBytes: number;
  Repeats: number;
};
export type ContextReport = {
  Pattern?: { Part: string; Hits: number } | null;
  Requests: number;
  Measured: number;
  Invalid: number;
  Legacy: number;
  Total: Shape;
  Peak: Sample | null;
  Latest: Sample | null;
  RepeatCount: number;
  RepeatBytes: number;
  UnknownRepeats: number;
  Repeated: RepeatedResult[] | null;
  Partial: boolean;
};

const parts = [
  "Instructions",
  "Tools",
  "Messages",
  "Results",
  "Other",
] as const;

export function jsonSize(bytes: number) {
  if (!Number.isSafeInteger(bytes) || bytes < 0) return "未知";
  if (bytes < 1024) return bytes + " 字节";
  const mib = bytes >= 1024 * 1024;
  const value = bytes / (mib ? 1024 * 1024 : 1024);
  return (
    value.toLocaleString("zh-CN", { maximumFractionDigits: 1 }) +
    (mib ? " MiB" : " KiB")
  );
}

function share(bytes: number, total: number) {
  const pct = (bytes * 100) / total;
  if (bytes > 0 && pct < 0.1) return "<0.1%";
  if (bytes < total && pct > 99.9) return ">99.9%";
  return Number(pct.toFixed(1)) + "%";
}

export function composition(shape?: Shape) {
  if (
    !shape ||
    !Number.isSafeInteger(shape.Total) ||
    shape.Total <= 0 ||
    parts.some((key) => !Number.isSafeInteger(shape[key]) || shape[key] < 0) ||
    parts.reduce((sum, key) => sum + shape[key], 0) !== shape.Total
  )
    return;
  const rows = parts.map((key) => ({
    key,
    bytes: shape[key],
    percent: share(shape[key], shape.Total),
  }));
  const largest = Math.max(...rows.map((r) => r.bytes));
  return {
    rows,
    leaders: rows.filter((r) => r.bytes === largest),
    total: shape.Total,
  };
}

export function coverage(r: ContextReport) {
  const missing = r.Requests - r.Measured - r.Invalid;
  return [
    "覆盖 " +
      r.Measured.toLocaleString() +
      " / " +
      r.Requests.toLocaleString() +
      " 次请求",
    missing > 0 && "缺失 " + missing.toLocaleString() + " 次",
    r.Invalid > 0 && "无效 " + r.Invalid.toLocaleString() + " 次",
  ]
    .filter(Boolean)
    .join(" · ");
}

export function repeatedSummary(r: ContextReport) {
  const text = r.RepeatCount
    ? "会话内重复携带工具结果 " +
      r.RepeatCount.toLocaleString() +
      " 次 · " +
      (r.RepeatBytes > 0 ? "已知 " + jsonSize(r.RepeatBytes) : "体积未知")
    : "未观察到重复携带工具结果";
  return text + (r.Partial ? "（工具记录不全）" : "");
}
