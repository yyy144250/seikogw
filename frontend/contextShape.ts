import type { Call } from "./history";
export const buckets = {
  Instructions: "系统与开发者指令",
  Tools: "工具定义",
  Messages: "消息与输入",
  Results: "工具结果",
  Other: "其余字段与格式",
  Total: "合计",
};
export type Shape = Record<keyof typeof buckets, number>;
export function previous(rows: Call[], current: Call) {
  if (!current.Session) return;
  let match: Call | undefined;
  let ambiguous = false;
  for (const row of rows) {
    if (
      row.Session !== current.Session ||
      row.Client !== current.Client ||
      row.Task?.ID !== current.Task?.ID ||
      row.OriginDevice !== current.OriginDevice ||
      row.At >= current.At
    )
      continue;
    if (!match || row.At > match.At) {
      match = row;
      ambiguous = false;
    } else if (row.At === match.At) ambiguous = true;
  }
  return ambiguous ? undefined : match;
}
export function diff(a: number | undefined, b: number | undefined) {
  if (a == null || b == null) return "—";
  return (b > a ? "+" : "") + (b - a).toLocaleString();
}

export type RecordedShape = Shape & { Version?: number };

export function differentClassification(a?: RecordedShape, b?: RecordedShape) {
  return !!a && !!b && (a.Version ?? 0) !== (b.Version ?? 0);
}

export function partDiff(
  key: keyof Shape,
  a?: RecordedShape,
  b?: RecordedShape,
) {
  if (differentClassification(a, b) && (key === "Messages" || key === "Results"))
    return "—";
  return diff(a?.[key], b?.[key]);
}
