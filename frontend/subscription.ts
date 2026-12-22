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
