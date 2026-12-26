import type { HealthRow, Pulse } from "./projectHealth";
import type { WeeklyReport } from "./projectWeekly";
import type { Usage } from "./usageFacts";

// The exported vocabulary is fixed. Keys only join signals to local rows.
// Never interpolate labels, signal prose or even unverified numeric fields.
const valid = (n: number) => Number.isSafeInteger(n) && n >= 0;
const count = (n: number) => (valid(n) ? n.toLocaleString("en-US") : "未知");
const calendar = new Intl.DateTimeFormat("sv-SE");
function range(from: number, until: number) {
  if (!valid(from) || !valid(until) || until <= from || until > 8.64e15)
    return "日期未知";
  return calendar.format(from) + " 至 " + calendar.format(until - 1);
}

function measured(u: Usage) {
  if (
    !valid(u.Known) ||
    u.Known > u.Requests ||
    !u.Known ||
    !valid(u.Input) ||
    !valid(u.Output)
  )
    return;
  const n = u.Input + u.Output;
  if (valid(n)) return n;
}

function price(u: Usage) {
  if (!valid(u.Priced) || u.Priced > u.Requests) return "计价未知";
  if (!u.Priced) return "未计价";
  if (!Number.isFinite(u.Cost) || u.Cost < 0) return "金额未知";
  const usd =
    u.Cost > 0 && u.Cost < 0.000001
      ? "< $0.000001"
      : "$" + u.Cost.toFixed(6).replace(/0{1,4}$/, "");
  return `已计价 ${usd}（${count(u.Priced)}/${count(u.Requests)} 次）`;
}

function usage(u: Usage, amounts: boolean) {
  if (!valid(u.Requests)) return "请求数未知";
  if (!u.Requests) return "无记录";
  const n = measured(u);
  const tokens =
    n === undefined
      ? "Token 未知"
      : count(n) +
        " Token" +
        (u.Known < u.Requests
          ? `（仅 ${count(u.Known)}/${count(u.Requests)} 次计量）`
          : "");
  const fields = [
    `${count(u.Requests)} 次请求`,
    `失败 ${count(u.FailedCalls)} 次`,
    tokens,
  ];
  if (amounts === true) fields.push(price(u));
  return fields.join("，");
}

function comparison(p: Pulse, amounts: boolean) {
  return usage(p.Before, amounts) + " → " + usage(p.After, amounts);
}

function insight(kind: string, row: HealthRow) {
  const { Before: a, After: b } = row;
  if (!valid(b.Requests) || !b.Requests) return;
  if (kind === "failures") {
    if (
      valid(b.FailedCalls) &&
      b.FailedCalls > 0 &&
      b.FailedCalls <= b.Requests
    )
      return `本期 ${count(b.Requests)} 次请求中有 ${count(b.FailedCalls)} 次失败。先核对失败类型与重试记录。`;
    return;
  }

  const before = measured(a),
    after = measured(b);
  if (
    !row.Tokens ||
    before === undefined ||
    after === undefined ||
    a.Known !== a.Requests ||
    b.Known !== b.Requests
  )
    return;
  if (kind === "volume_up" && b.Requests > a.Requests)
    return `请求从 ${count(a.Requests)} 次增至 ${count(b.Requests)} 次。对比各用途的请求次数。`;
  const oldMean = before / a.Requests,
    newMean = after / b.Requests;
  const mean = (n: number) =>
    n.toLocaleString(
      "en-US",
      n > 0 && n < 1
        ? { maximumSignificantDigits: 2 }
        : { maximumFractionDigits: 1 },
    );
  const shift = mean(oldMean) + " → " + mean(newMean);
  if (kind === "mean_up" && newMean > oldMean)
    return `单次平均 Token 上升（${shift}）。对比同类任务的输入长度和输出规模。`;
  if (kind === "mean_down" && newMean < oldMean)
    return `单次平均 Token 下降（${shift}）。核对任务类型和完成情况后再评估效果。`;
}

export function weeklyMarkdown(
  report: WeeklyReport,
  { agent = false, amounts = false } = {},
) {
  const { Previous, From, Until } = report.Period;
  const rows = report.Rows.map((row, i) => ({ id: "P" + (i + 1), row }));
  const byKey = new Map(rows.map((item) => [item.row.Key, item]));
  const signals: string[] = [];
  for (const s of report.Signals ?? []) {
    const item = byKey.get(s.Key);
    if (!item) continue;
    const text = insight(s.Kind, item.row);
    if (text) signals.push(`- ${item.id} · ${text}`);
  }
  const lines = [
    "# AI 开发项目周报",
    "",
    `上期 ${range(Previous, From)} → 本期 ${range(From, Until)}（本地日期）`,
    "",
    rows.length
      ? `仅统计本机出口。本期活跃 ${count(report.Active)} 个项目，两期 Token 可比 ${count(report.Comparable)}/${rows.length} 个。缺少记录或计量不全时不比较用量。`
      : "仅统计本机出口。两周都没有已归属项目的请求。",
    ...(amounts === true
      ? ["金额仅含已计价的请求。计价不全时不比较费用。"]
      : []),
    "",
    `- 已归属 · ${comparison(report.Assigned, amounts)}`,
    `- 未归属（单列） · ${comparison(report.Unassigned, amounts)}`,
    "",
    "## 建议复核",
    "",
    ...(signals.length ? signals : ["暂无足够依据提出具体建议。"]),
  ];
  if (rows.length)
    lines.push("", "## 项目明细（上期 → 本期，代号仅本次有效）", "");
  for (const { id, row } of rows)
    lines.push(`- ${id} · ${comparison(row, amounts)}`);
  if (agent)
    lines.unshift(
      "请根据下方周报，优先列出最多三项值得复核的变化。每项引用项目代号和数据，区分事实与推测，并给出下一步验证方法。证据不足时说明缺口，请勿推断开发效率或还原项目身份。",
      "",
    );
  return lines.join("\n");
}

export async function copyWeekly(
  preview: string,
  write: (text: string) => Promise<unknown>,
) {
  try {
    return (await write(preview)) !== false;
  } catch {
    return false;
  }
}
