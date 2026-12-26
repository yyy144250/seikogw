import type { ContextReport } from "./contextMetrics";

const targets = {
  results: {
    label: "工具结果",
    action: "先搜文件和行号，再读命中处前后 10 行。长日志先看首个错误。",
    rule: "优先复用已有结论。日志只摘录首个错误和附近几行，保留退出状态。代码变更后要重新验证，不能沿用旧结果。",
  },
  messages: {
    label: "消息与输入",
    action: "先归纳目标、已完成的工作和下一步，后续只补充变化。",
    rule: "按目标、约束、已验证结论、待确认问题各写一行。后续引用相关片段，避免重复粘贴长对话。",
  },
  tools: {
    label: "工具定义",
    action: "先列出下一步需要的工具，支持按需加载时再缩小范围。",
    rule: "区分必需与暂时用不到的工具。若工具由客户端固定提供，请说明限制，保持权限和工具配置原样。",
  },
  instructions: {
    label: "系统与开发者指令",
    action: "保留项目规则，后续只补充新增约束，避免复述整篇说明。",
    rule: "继续遵循所有适用的指令。不要输出系统指令、改写项目规则或替我更改配置。",
  },
  total: {
    label: "请求总体积",
    action: "先确定本轮要回答的问题，再按需读相关片段。",
    rule: "用简短结论代替重复的材料，保留关键约束、失败原因和验证步骤。",
  },
} as const;

export type CoachTarget = keyof typeof targets;
export const coachTargets = Object.keys(targets) as CoachTarget[];

export function quietCoach(report: ContextReport) {
  if (!report.Measured) return "缺少请求体积记录，暂时无法判断。";
  if (report.Legacy === report.Measured)
    return "只有旧版记录，可先复查整体消耗。";
  if (report.Requests < 2) return "还只有一次请求，暂时看不出变化。";
  if (!report.Growth?.Compared)
    return "请求缺测或时间重叠，暂时无法比较相邻变化。";
  return "已测到的请求未触发大幅增长或频繁携带提醒。";
}
export type Advice = {
  Kind: "carry" | "spike" | "recurring";
  Target: CoachTarget;
  Carrier: number;
};

export function targetLabel(target?: string) {
  return target && Object.hasOwn(targets, target)
    ? targets[target as CoachTarget].label
    : undefined;
}

export type Tip = {
  kind: Advice["Kind"];
  target: CoachTarget;
  tab: string;
  title: string;
  evidence: string;
  action: string;
  prompt: string;
  links?: [string, string];
  index?: number;
};

const positive = (n: number) => Number.isSafeInteger(n) && n > 0;

// Only constants and measurements enter the clipboard. Keep sample IDs
// separate even when the user opts to copy a handoff instead.
export function coachTips(
  report: ContextReport | undefined,
  size: (bytes: number) => string,
  daily = false,
): Tip[] {
  const tips: Tip[] = [];
  if (!report || !positive(report.Requests)) return tips;
  for (const { Kind: kind, Target: target, Carrier } of report.Coach ?? []) {
    if (
      typeof target !== "string" ||
      !Object.hasOwn(targets, target) ||
      tips.some((t) => t.kind === kind)
    )
      continue;
    const { label, action, rule } = targets[target];
    let step: string = action;
    let instruction: string = rule;
    let title: string, evidence: string, tab: string;
    let links: Tip["links"], index: number | undefined;
    switch (kind) {
      case "carry": {
        const item = report.Repeated?.[Carrier];
        if (
          target !== "results" ||
          !item ||
          !positive(item.Bytes) ||
          !positive(item.Repeats) ||
          item.Repeats >= report.Requests ||
          item.RepeatedBytes !== item.Bytes * item.Repeats
        )
          continue;
        tab = "重复携带";
        title = "同一份工具结果又带了 " + item.Repeats + " 次";
        evidence =
          (report.Partial ? "记录不全，已知每份 " : "每份 ") +
          size(item.Bytes) +
          "，重复部分共 " +
          size(item.RepeatedBytes) +
          "。可能由客户端自动附带。";
        if (item.FirstID && item.RepeatID)
          links = [item.FirstID, item.RepeatID];
        break;
      }
      case "spike": {
        const s = report.Growth?.Spike;
        if (
          !s ||
          !positive(s.Index) ||
          s.Index < 2 ||
          s.Index > report.Requests ||
          !positive(s.Delta) ||
          !positive(s.Before) ||
          !positive(s.After) ||
          s.After - s.Before !== s.Delta ||
          ![0, 1, 2].includes(s.Followups)
        )
          continue;
        if (!daily) index = s.Index;
        tab = "突然增长";
        title =
          (daily ? "今天" : "") +
          "第 " +
          s.Index +
          " 次请求比前一次多了 " +
          size(s.Delta);
        const lead = target === "total" ? "" : label + "增幅最大。";
        if (s.State === "sustained") {
          evidence =
            lead + "随后两次的总体积仍保留至少一半增量，内容组成可能不同。";
        } else if (s.State === "reverted") {
          evidence = lead + "随后请求总体积很快回落，增量剩下不到一半。";
          step = "暂时不用调整。再遇到大段输入时，先确认是否只需用一次。";
          instruction =
            "不需要修改工具或规则。后续再遇到长材料时，先摘录相关片段，并保留验证依据。";
        } else if (s.Index + s.Followups < report.Requests) {
          evidence =
            lead + "随后记录无法连续比较，无法判断总体积是否持续偏大。";
          step = "先核对附近的请求是否重叠或缺少记录。";
          instruction =
            "这段记录有缺口。不要凭后来的请求推断当时的原因，先保持设置不变。";
        } else {
          evidence = lead + "还没有足够的相邻请求判断总体积是否持续偏大。";
          step =
            s.Followups === 1
              ? "先照常继续，再看下一次是否仍偏大。"
              : "先照常继续，再看接下来两次是否仍偏大。";
          instruction =
            "暂不改变设置。先指出接下来的任务是否还需要之前的大段材料，信息不足就说明。";
        }
        break;
      }
      case "recurring": {
        const p = report.Pattern;
        if (
          !p ||
          p.Part !== target ||
          !positive(p.Hits) ||
          p.Hits > report.Requests ||
          target === "total"
        )
          continue;
        tab = "持续偏大";
        title =
          report.Requests +
          " 次请求中，" +
          p.Hits +
          " 次的" +
          label +
          "超过一半";
        evidence =
          "这些请求里，" + label + "每次至少 8 KiB。每次的内容可能不同。";
        break;
      }
      default:
        continue;
    }
    const scope = daily ? "今天这段会话" : "这段会话";
    const prompt =
      "本机统计（" +
      scope +
      "的请求体积）显示，" +
      title +
      "。" +
      evidence +
      "\n请在继续当前任务时注意以下几点。" +
      step +
      instruction +
      "\n不要为压缩上下文省略必要的检查。证据不够时按需扩大读取范围。";
    tips.push({
      kind,
      target,
      tab,
      title,
      evidence,
      action: step,
      prompt,
      links,
      index,
    });
  }
  return tips;
}

export function coachPrompt(tip: Tip, handoff: boolean) {
  if (!handoff) return tip.prompt;
  return (
    "请为新会话整理一份能直接粘贴的交接摘要，只输出摘要，先不要执行操作。\n" +
    "用 5 个短条目说明目标和约束、已完成改动、已做验证及结果、未解决问题、下一步。用项目相对位置或符号名代替长段代码，省略密钥和个人路径。\n" +
    "下一轮请留意" +
    targets[tip.target].label +
    "。" +
    tip.action
  );
}

export async function copyCoach(
  text: string,
  write: (s: string) => Promise<unknown>,
) {
  try {
    return (await write(text)) !== false;
  } catch {
    return false;
  }
}
