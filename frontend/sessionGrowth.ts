import type { RecordedShape } from "./contextShape";

export type GrowthChange = {
  Index: number;
  Delta: number;
  Part: string;
  PartDelta: number;
};
export type GrowthSummary = {
  Spikes?: number;
  Spike?:
    | (GrowthChange & {
        Before: number;
        After: number;
        State: "sustained" | "reverted" | "uncertain";
        Followups: number;
        Last: number;
      })
    | null;
  Requests: number;
  Compared: number;
  Increases: number;
  Decreases: number;
  Rise: GrowthChange | null;
  Fall: GrowthChange | null;
};
export type GrowthPoint = {
  Index: number;
  ID: string;
  At: number;
  Shape: RecordedShape | null;
  Purpose: string;
  Outcome: string;
  Input: number | null;
  Cached: number | null;
  HasTools: boolean;
  Change: GrowthChange | null;
  Gap: string;
};
export type GrowthPage = {
  Snapshot: number;
  Total: number;
  Start: number;
  Size: number;
  Previous: GrowthPoint | null;
  Points: GrowthPoint[];
};
export type CarryTrail = {
  NewResults: number;
  ExistingResults: number;
  Repeats: number;
  UnknownRepeats: number;
  RepeatBytes: number;
  Partial: boolean;
  Items:
    | {
        Name: string;
        Bytes: number;
        RepeatedBytes: number;
        Repeats: number;
        NextID: string;
        LastID: string;
      }[]
    | null;
};

export function firstSelection(summary: GrowthSummary, initialIndex?: number) {
  if (
    initialIndex &&
    Number.isInteger(initialIndex) &&
    initialIndex > 0 &&
    initialIndex <= summary.Requests
  )
    return initialIndex;
  return summary.Rise?.Index ?? summary.Requests;
}

// Reject stale pages before using a local request ID to open a detail panel.
export function checkedPage(
  page: GrowthPage,
  snapshot: number,
  total: number,
  index: number,
) {
  const { Start, Size, Points, Previous } = page;
  if (
    page.Snapshot !== snapshot ||
    page.Total !== total ||
    Start < 1 ||
    Size < 1 ||
    index < Start ||
    index > total ||
    index >= Start + Size ||
    Points.length !== Math.min(Size, total - Start + 1) ||
    !Points.every((point, i) => point.Index === Start + i && !!point.ID) ||
    (Start === 1 ? !!Previous : Previous?.Index !== Start - 1 || !Previous.ID)
  )
    throw new Error("会话记录已发生变化，请重新打开时间线");
  return page;
}

export function selectedPair(page: GrowthPage, index: number) {
  const offset = index - page.Start;
  return {
    point: page.Points[offset],
    previous: offset === 0 ? page.Previous : page.Points[offset - 1],
  };
}

export function gapReason(reason: string) {
  switch (reason) {
    case "missing":
      return "这次缺少入口 JSON 记录，无法计算变化";
    case "previous_missing":
      return "上次缺少入口 JSON 记录，不能跳过它比较";
    case "first":
      return "这是会话的首次请求，作为起点";
    case "timing":
      return "缺少有效时间，无法核实请求先后";
    case "overlap":
      return "请求时间有重叠，无法确认上下文承接关系";
    case "version":
      return "两次记录的分类版本不同，不计算增减";
    default:
      return "缺少比较依据";
  }
}

export function carryLinks(item: NonNullable<CarryTrail["Items"]>[number]) {
  if (!item.NextID) return [];
  const links = [{ id: item.NextID, label: "下次携带" }];
  if (item.LastID && item.NextID !== item.LastID)
    links.push({ id: item.LastID, label: "最后携带" });
  return links;
}
