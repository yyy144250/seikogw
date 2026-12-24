export type GrantDetails = {
  ServiceID: string;
  Origin: string;
  Models: string[] | null;
  Limit: number;
  Used: number | null;
  PairedAt: number;
  SeenAt: number;
  FailedAt: number;
  RecoveredAt: number;
  LastCall: number;
  SyncedAt: number;
  Paused: boolean;
  Revoked: boolean;
};

export type DeviceView = {
  LocalName: string;
  Details: Record<string, GrantDetails>;
  ServiceID: string;
  Advertised: boolean;
  Persistent: boolean;
  Until: number;
  ResumeProblem: string;
  Reviews: Record<string, boolean>;
  Tasks: Record<string, boolean>;
  Requests: Record<string, string>;
  Address: string;
  IPs: string[];
  Granted: string[];
  Models: Record<string, string>;
  Expires: Record<string, number>;
  Remembered: Record<string, boolean>;
  Names: Record<string, string>;
  Sources: Record<string, string>;
};

// Invitation hints are only for selecting the form field. Pairing still checks
// the pinned service and validates the actual grant against the chosen purpose.
export function invitationHint(raw: string) {
  try {
    const text = raw.trim();
    if (!text || text.length > 8192) return "";
    const parsed = JSON.parse(
      atob(text.replaceAll("-", "+").replaceAll("_", "/")),
    );
    const purpose = parsed?.Purpose;
    return typeof purpose === "string" &&
      ["usage", "tasks", "review", "model"].includes(purpose)
      ? purpose
      : "";
  } catch {
    return "";
  }
}

export function providers(v: DeviceView) {
  const groups = new Map<string, string[]>();
  for (const id of Object.keys(v.Sources).sort()) {
    const key = v.Details[id]?.ServiceID || id;
    const list = groups.get(key) ?? [];
    list.push(id);
    groups.set(key, list);
  }
  return Array.from(groups.values());
}

export function connection(
  d: GrantDetails,
  expiry: number,
  now: number,
  issued = false,
) {
  if (expiry > 0 && expiry * 1000 <= now) return "已到期";
  if (d.Revoked) return "授权已失效";
  if (d.Paused) return "已暂停授权";
  if (d.FailedAt > 0) return "暂时无法连接";
  if (!d.SeenAt || now - d.SeenAt > 120_000 || d.SeenAt > now)
    return "在线状态未知";
  if (issued) return "近期有连接";
  if (d.RecoveredAt > 0 && now - d.RecoveredAt < 120_000) return "连接已恢复";
  return "近期在线";
}

export function quota(d: GrantDetails) {
  const limit = d.Limit > 0 ? d.Limit + " 次" : "不限次数";
  return d.Used == null
    ? "已用次数未知 · " + limit
    : "已受理 " + d.Used + " / " + limit;
}

export function timeLabel(at: number) {
  return at ? new Date(at).toLocaleString() : "暂无记录";
}

export function nextStep(state: string) {
  switch (state) {
    case "offline":
      return "请确认对方未休眠、共享仍开启，且两台电脑在同一私网，再重新检查。";
    case "exhausted":
      return "请对方创建有可用次数的新邀请，再配对。";
    case "revoked":
      return "请对方重新发出邀请，配对后移除旧授权。";
    case "suspended":
      return "请对方在设备共享中恢复这条授权。";
    case "paused":
      return "请对方启动统一网关，原授权有效时无需重新配对。";
    case "unavailable":
      return "请对方检查模型是否隐藏、密钥是否启用，并核对两端版本。";
    case "removed":
      return "连接已移除，请重新配对。";
    case "unknown":
      return "请重新检查，若仍未确认，请核对两端版本。";
    default:
      return "";
  }
}

export function usageBreakdown(report: {
  Local: string;
  Exits: Record<string, { Requests: number }>;
}) {
  const local = report.Exits[report.Local]?.Requests ?? 0;
  const peers = Object.entries(report.Exits).filter(
    ([id]) => id !== report.Local,
  );
  return {
    local,
    remote: peers.length
      ? peers.reduce((n, [, row]) => n + row.Requests, 0)
      : undefined,
  };
}

// One service can issue multiple grants. Unknown or expired observations
// cannot establish reachability and do not imply a device is offline.
export function sharingSummary(v: DeviceView, now: number) {
  if (v.ResumeProblem) return "共享待检查";
  const local = v.Address ? "本机共享中" : "未开启共享";
  const groups = providers(v);
  const state = (id: string, issued = false) =>
    v.Details[id] && connection(v.Details[id], v.Expires[id], now, issued);
  if (groups.length) {
    const count = groups.filter((ids) =>
      ids.some((id) => {
        const status = state(id);
        return status === "近期在线" || status === "连接已恢复";
      }),
    ).length;
    return local + " · 近 2 分钟在线 " + count + " / " + groups.length;
  }
  if (v.Granted.some((id) => state(id, true) === "近期有连接"))
    return local + " · 近 2 分钟有连接";
  return local;
}
