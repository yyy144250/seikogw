// subscription.ts：整理 Codex 额度窗口的展示文案，并判断快照是否过期。
export type WindowUsage = {
  UsedPercent: number | null; // 已用百分比。未知时为空
  WindowDurationMins: number; // 窗口长度，分钟
  ResetsAt: number; // 重置时间，Unix 秒
};
export type Subscription = {
  Models: { Model: string; DisplayName: string; IsDefault: boolean }[] | null; // 原生模型列表
  Identity: {
    Type: string; // 登录方式
    Email: string; // 登录邮箱
    PlanType: string; // 订阅档位
    WorkspaceName: string; // 工作区名称
  } | null;
  Limits: {
    Primary: WindowUsage | null; // 主额度窗口
    Secondary: WindowUsage | null; // 次额度窗口
    PlanType: string; // 额度所属档位
  } | null;
  Resets: number | null; // 可用重置次数
  At: number; // 快照时间，Unix 毫秒
};
export function periodName(m: number, fallback: string) {
  if (!m) return fallback;
  return m % 1440 === 0
    ? m / 1440 + " 天"
    : m % 60 === 0
      ? m / 60 + " 小时"
      : m + " 分钟";
}
export function identityLabel(s: Subscription, masked: boolean) {
  const a = s.Identity;
  if (!a) return "未登录";
  if (a.Type === "apiKey") return "API Key 登录";
  if (a.Type !== "chatgpt") return "其他登录方式";
  if (!a.Email) return "ChatGPT · 邮箱未提供";
  return masked ? a.Email.slice(0, 1) + "••••@••••" : a.Email;
}

export function quotaHint(s: Subscription, now: number) {
  if (s.Identity?.Type !== "chatgpt") return "";
  const windows = [s.Limits?.Primary, s.Limits?.Secondary];
  // 快照超过 15 分钟，或任一窗口已经过了重置时间，都视为过期，避免按旧额度做选择。
  if (
    now - s.At >= 15 * 60_000 ||
    windows.some((w) => w?.ResetsAt && w.ResetsAt * 1000 <= now)
  )
    return "额度快照已过期，请刷新后再选择。";
  const known = windows.flatMap((w, i) =>
    w?.UsedPercent == null
      ? []
      : [
          {
            label: periodName(w.WindowDurationMins, i ? "次窗口" : "主窗口"),
            left: Math.max(0, 100 - w.UsedPercent),
          },
        ],
  );
  if (!known.length) return "当前额度未知，请刷新或在 Codex 中核对。";
  const detail = known
    .map((w) => w.label + " 剩余 " + Number(w.left.toFixed(1)) + "%")
    .join(" · ");
  return known.some((w) => w.left <= 10)
    ? detail + "。额度紧张，可等待重置或手动选择网关模型。"
    : detail;
}

// Keep only independent observations from the current quota cycle.
export function quotaSeries(
  history: import("./PlanQuota").Sample[],
  key: "Primary" | "Secondary",
) {
  const current = history.at(-1)?.[key];
  if (!current) return [];
  const points: number[] = [];
  let last = Infinity;
  for (let i = history.length - 1; i >= 0 && points.length < 60; i--) {
    const row = history[i],
      p = row[key];
    if (!p) continue;
    if (p.Minutes !== current.Minutes || p.Reset !== current.Reset) break;
    const at = p.Observed || row.At;
    if (at >= last) continue;
    last = at;
    points.push(p.Used);
  }
  return points.reverse();
}
