import type { ContextReport } from "./contextMetrics";
import type { SessionFinding } from "./SessionFindings";

export type CostOpportunity = Omit<SessionFinding, "Kind"> & {
  Kind: "tool_carry" | "input_growth" | "cache_drop";
  Bytes: number;
  Partial: boolean;
};

export type DailyOpportunity = {
  Session: string;
  Opportunity: CostOpportunity;
};

// The prompt is also the clipboard payload. Only choose fixed instructions,
// never interpolate session labels, request data or the raw part name.
const parts = {
  messages: [
    "历史消息",
    "请先用三句话总结当前目标、已完成的工作和待解决的问题。后续只引用相关片段，别重贴整段历史。",
  ],
  tools: [
    "工具定义",
    "请先列出下一步需要的工具。如果可以按需加载，只加载这些工具，其他工具等用到时再加。",
  ],
  instructions: [
    "系统指令",
    "请保留所有适用规则，后续只补充新增约束，避免在每轮回复中复述整份项目说明。",
  ],
  results: [
    "工具结果",
    "请先按关键词定位文件和行号，每次只读命中处前后各 10 行。已有结果只引用结论，缺少信息时再扩大范围。",
  ],
} as const;

type Trial = {
  Kind: "recurring_part";
  Part: keyof typeof parts;
  Hits: number;
  Samples: number;
};

export function contextTrial(report?: ContextReport): Trial | undefined {
  const signal = report?.Pattern;
  if (!report || !signal || !Object.hasOwn(parts, signal.Part)) return;
  return {
    Kind: "recurring_part",
    Part: signal.Part as keyof typeof parts,
    Hits: signal.Hits,
    Samples: report.Requests,
  };
}

export type Suggestion = CostOpportunity | Trial;

export function opportunityText(o: Suggestion) {
  if (o.Kind === "recurring_part") {
    const [name, prompt] = parts[o.Part];
    const label = o.Part === "messages" ? "消息与输入" : name;
    return {
      fact: `${o.Samples} 次请求里，${o.Hits} 次的${label}超过入口 JSON 的一半`,
      detail:
        "每次至少 8 KiB，至少出现 3 次且覆盖三分之二的请求。内容可能各不相同，先小范围试一次再复查。",
      prompt,
    };
  }
  if (o.Kind === "tool_carry") {
    return {
      fact: `同一份工具结果又被带入 ${o.Hits} 次请求，额外携带 ${o.Bytes.toLocaleString()} B`,
      detail:
        (o.Partial ? "记录不全，只统计可见部分。" : "") +
        "可能来自历史上下文，无法据此判断工具重复执行或能省多少费用。",
      prompt: parts.results[1],
    };
  }
  const part =
    o.DeltaBytes && Object.hasOwn(parts, o.Part)
      ? parts[o.Part as keyof typeof parts]
      : undefined;
  const change = part
    ? `请求中${part[0]}${o.DeltaBytes > 0 ? "增加" : "减少"} ${Math.abs(o.DeltaBytes).toLocaleString()} B。`
    : "";
  const count = `${o.Samples} 对可比请求中有 ${o.Hits} 对`;
  if (o.Kind === "input_growth") {
    return {
      fact: `相邻两次请求的输入从 ${o.Before.toLocaleString()} 增至 ${o.After.toLocaleString()} Token`,
      detail: count + "输入至少翻倍，增量达到 1,024 Token 或更多。" + change,
      prompt:
        part?.[1] ??
        "请先概括已有结论，只读取下一步需要的代码片段。长日志只保留首个错误和附近的几行。",
    };
  }
  const rate = (v: number) => (v * 100).toFixed(1) + "%";
  return {
    fact: `输入量相近，缓存读取占比从 ${rate(o.BeforeRate)} 降至 ${rate(o.AfterRate)}`,
    detail:
      count + "下降至少 25 个百分点。" + change + "仅凭这些变化无法确定原因。",
    prompt:
      "请保持固定说明和工具定义的顺序，把这轮的新问题、时间和日志放在末尾。下次用同一模型核对缓存读取占比。",
  };
}

export function otherFindings(
  findings: SessionFinding[],
  attributed: boolean,
  focus?: CostOpportunity | null,
) {
  return findings.filter(
    (f) =>
      f.Kind !== focus?.Kind &&
      (!attributed || f.Kind === "cache_drop" || f.Kind === "input_growth"),
  );
}

export async function copyOpportunity(
  o: Suggestion,
  write: (text: string) => Promise<unknown>,
) {
  try {
    const ok = await write(opportunityText(o).prompt);
    return ok === false ? "failed" : "done";
  } catch {
    return "failed";
  }
}
