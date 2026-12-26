import type { CostCheck } from "./costCheck";
import type { RecordedShape, Shape } from "./contextShape";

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
  Coach?: import("./contextCoach").Advice[] | null;
  Growth?: import("./sessionGrowth").GrowthSummary;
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

export function contextChange(check: CostCheck) {
  const { Before: b, After: a } = check;
  if (check.State !== "ready" || !(b.Samples > 0 && a.Samples > 0)) return;
  const before = composition(b.Context ?? undefined);
  const after = composition(a.Context ?? undefined);
  const parts = before?.rows ?? after?.rows;
  const keys = parts ? [...parts.map(({ key }) => key), "Total" as const] : [];
  const format = (n: number | undefined) =>
    n === undefined
      ? "未知"
      : n.toLocaleString("zh-CN", { maximumFractionDigits: 1 });
  const rows = keys.map((key) => {
    const left = before && b.Context ? b.Context[key] / b.Samples : undefined;
    const right = after && a.Context ? a.Context[key] / a.Samples : undefined;
    // Compute the change before rounding either average for display.
    const delta =
      left !== undefined && right !== undefined ? right - left : undefined;
    return {
      key,
      before: format(left),
      after: format(right),
      change:
        delta === undefined ? "—" : (delta > 0 ? "+" : "") + format(delta),
      delta,
    };
  });
  const total = rows.at(-1)?.delta;
  if (total === undefined) {
    const side = before ? "调整后" : after ? "调整前" : "调整前后";
    return { rows, summary: side + "缺少完整记录" };
  }
  const size = Math.abs(total);
  const summary =
    total === 0
      ? "每次平均体积持平（变化 0 字节）"
      : (total > 0 ? "平均每次增加 " : "平均每次减少 ") +
        (size < 1024 ? format(size) + " 字节" : jsonSize(Math.round(size)));
  return { rows, summary };
}

export function recorded(s?: RecordedShape) {
  const v = s?.Version ?? 0;
  if (!s || (v !== 0 && v !== 1) || s.Total < 2 || s.Total > 2 << 20) return;
  return composition(s);
}

export function carrySummary(t: import("./sessionGrowth").CarryTrail) {
  if (!t.NewResults)
    return t.ExistingResults
      ? "能识别的工具结果都在之前出现过"
      : "没有可追踪的工具结果";
  const first = "首次看到 " + t.NewResults + " 份工具结果";
  if (!t.Repeats) return first + "，暂未观察到后续携带";
  const sizes = t.RepeatBytes ? "已知 " + jsonSize(t.RepeatBytes) : "体积未知";
  const missing =
    t.UnknownRepeats && t.RepeatBytes
      ? "，另有 " + t.UnknownRepeats + " 次大小未知"
      : "";
  return (
    first +
    "，后续携带 " +
    t.Repeats.toLocaleString() +
    " 次 · " +
    sizes +
    missing
  );
}

// Use the target saved when the user started, even if the latest suggestion
// is different. The two windows need not have the same number of samples.
export function targetChange(check: CostCheck) {
  const { Target, Before: b, After: a } = check;
  if (!Target || check.State !== "ready") return;
  if (
    b.LegacyContext ||
    a.LegacyContext ||
    !b.Samples ||
    !a.Samples ||
    !composition(b.Context ?? undefined) ||
    !composition(a.Context ?? undefined)
  )
    return "缺少同一分类下的完整记录，暂时不能比较体积。";
  const key = (
    {
      results: "Results",
      messages: "Messages",
      instructions: "Instructions",
      tools: "Tools",
      total: "Total",
    } as const
  )[Target];
  if (typeof key !== "string") return;
  const before = b.Context![key] / b.Samples;
  const after = a.Context![key] / a.Samples;
  const delta = after - before;
  function format(n: number) {
    return n < 1024
      ? n.toLocaleString("zh-CN", { maximumFractionDigits: 1 }) + " 字节"
      : jsonSize(Math.round(n));
  }
  if (!delta) return "每次平均持平（" + format(before) + "）";
  return (
    "每次平均" +
    (delta > 0 ? "增加 " : "减少 ") +
    format(Math.abs(delta)) +
    "（" +
    format(before) +
    " → " +
    format(after) +
    "）"
  );
}
