export type WindowUsage = {
  UsedPercent: number | null;
  WindowDurationMins: number;
  ResetsAt: number;
};
export type Subscription = {
  Models: { Model: string; DisplayName: string; IsDefault: boolean }[] | null;
  Identity: {
    Type: string;
    Email: string;
    PlanType: string;
    WorkspaceName: string;
  } | null;
  Limits: {
    Primary: WindowUsage | null;
    Secondary: WindowUsage | null;
    PlanType: string;
  } | null;
  Resets: number | null;
  At: number;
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
