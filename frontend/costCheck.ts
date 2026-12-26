import type { CoachTarget } from "./contextCoach";
import type { api } from "./desktop";
import type { Shape } from "./contextShape";

export type CostWindow = {
  IDs: string[] | null;
  Samples: number;
  Excluded: number;
  ExcludedBy: {
    Timing: number;
    Purpose: number;
    Evidence: number;
    Conditions: number;
    Classification?: number;
  };
  Overflow: number;
  MeanInput: number;
  MeanResultBytes: number | null;
  Context?: Shape | null;
  LegacyContext?: boolean;
  CacheRatio: number | null;
  MeanCost: number | null;
};

export type CostCheck = {
  CutAt: number;
  Target?: CoachTarget | "";
  Snapshot: number;
  Latest: number;
  State: "unavailable" | "changed" | "waiting" | "ready";
  Limited: boolean;
  Before: CostWindow;
  After: CostWindow;
};

export type CheckAction = "read" | "start" | "clear";

type CheckAPI = Pick<
  ReturnType<typeof api>,
  "CostCheck" | "StartCostCheck" | "StartContextCheck" | "ClearCostCheck"
>;

export function hasMarker(check: CostCheck | null) {
  return !!check && check.State !== "unavailable";
}

// Writes only originate in click handlers. Reopening a report is read-only.
export async function runCheck(
  api: CheckAPI,
  key: string,
  action: CheckAction,
  check: CostCheck | null,
  target?: CoachTarget,
) {
  if (action === "read") return api.CostCheck(key);
  if (action === "start" && !hasMarker(check)) {
    return target
      ? api.StartContextCheck(key, target)
      : api.StartCostCheck(key);
  }
  if (action === "clear" && check && hasMarker(check)) {
    await api.ClearCostCheck(key, check.CutAt);
    return null;
  }
  throw Error("请重新读取复查标记。");
}

export function excludedReasons(w: CostWindow) {
  if (!w.ExcludedBy || !w.Excluded) return "";
  const { Timing, Purpose, Evidence, Conditions } = w.ExcludedBy;
  return [
    Timing && `时间重叠或不在观察期 ${Timing} 次`,
    Purpose && `辅助或其他用途（含未知） ${Purpose} 次`,
    w.ExcludedBy.Classification &&
      `上下文分类版本不同 ${w.ExcludedBy.Classification} 次`,
    Conditions && `模型、账号或配置等条件不同 ${Conditions} 次`,
    Evidence && `未成功或缺少可靠计量等证据 ${Evidence} 次`,
  ]
    .filter(Boolean)
    .join("，");
}

export function checkHint(check: CostCheck | null) {
  switch (check?.State) {
    case "unavailable":
      if (check.Target && check.Before.LegacyContext)
        return "未保存标记。旧记录没有区分命令和补丁结果，请在当前版本完成一次有计量的普通请求再开始。";
      return "未保存标记。缺少可比较的普通请求，请在本会话完成一次有计量的普通请求再开始。";
    case "changed":
      return "历史请求的会话归属有变化，或后来写入的请求与基准重叠。请清除标记后重新开始。";
    case "waiting":
      if (check.After.ExcludedBy?.Classification)
        return "上下文分类版本已变化，无法直接比较。请清除标记，用新版网关的一次普通请求作为新起点，再标记复查。";
      return "还没有可比的后续请求。请在本会话保持模型和设置不变，完成一次普通请求后刷新复查。";
    case "ready":
      const difference = check.After.MeanInput - check.Before.MeanInput;
      const change =
        difference === 0
          ? "持平"
          : (difference > 0 ? "增加 " : "减少 ") +
            Math.abs(difference).toLocaleString(undefined, {
              maximumFractionDigits: 1,
            }) +
            " Token";
      return (
        "标记后每次请求的平均输入" +
        change +
        "。任务内容也会影响用量，无法仅凭这些样本判断原因。"
      );
    default:
      return "以点击时的最新记录为起点。调整后在本会话继续任务，再回来刷新复查。";
  }
}

export function checkRows(check: CostCheck, usd: (n: number) => string) {
  const { Before: b, After: a } = check;
  if (check.State !== "ready" || !b.Samples || !a.Samples) return [];
  const number = (v: number) =>
    v.toLocaleString(undefined, { maximumFractionDigits: 1 });
  const row = (
    label: string,
    key: "MeanInput" | "MeanResultBytes" | "CacheRatio" | "MeanCost",
    format = number,
  ) => {
    const value = (w: CostWindow) => (w[key] == null ? "未知" : format(w[key]));
    const left = b[key],
      right = a[key];
    // A shared scale within one row only. Omit both bars if either
    // measurement is missing. Cache has a natural 0–100% scale.
    const max =
      left == null || right == null
        ? 0
        : key === "CacheRatio"
          ? 1
          : Math.max(left, right);
    return {
      label,
      before: value(b),
      after: value(a),
      bars:
        max > 0 && left != null && right != null
          ? [left / max, right / max]
          : null,
    };
  };
  const rows = [
    row("平均输入（Token）", "MeanInput"),
    row("每次工具结果（B）", "MeanResultBytes"),
  ];
  if (!check.Limited) {
    rows.push(
      row("缓存读取占比", "CacheRatio", (v) => (v * 100).toFixed(1) + "%"),
      row("平均估算费用", "MeanCost", usd),
    );
  }
  return rows;
}

export type CostWatch = Pick<CostCheck, "CutAt" | "Target"> & {
  Key: string;
  Name: string;
};

// A mark can be cleared or replaced from another window after the overview
// loaded. Do not show the new comparison below the old target or start date.
export async function readWatch(
  api: Pick<CheckAPI, "CostCheck">,
  item: CostWatch,
) {
  const current = await api.CostCheck(item.Key);
  return current &&
    current.CutAt === item.CutAt &&
    (current.Target ?? "") === (item.Target ?? "")
    ? current
    : null;
}
