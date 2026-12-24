import type { PublishedModel } from "./desktop";

export const demoModel = "test/0/0/seiko-check";
export const isDemo = (model: string) =>
  !!peerGrant(model) && model.split("/").slice(2).join("/") === demoModel;
export const peerLabels = {
  ready: "网关就绪",
  exhausted: "共享端授权次数已用完",
  paused: "共享端网关暂停",
  suspended: "提供方已暂停此授权",
  offline: "设备暂时无法连接",
  removed: "连接已移除",
  unavailable: "模型已停用或版本不兼容",
  revoked: "授权已失效",
  unknown: "无法确认状态",
  checking: "正在检查",
};
export type PeerState = keyof typeof peerLabels;

export function peerGrant(model: string) {
  return model.startsWith("peer/") ? model.split("/")[1] : "";
}

export function peerInfo(
  model: string,
  ms: PublishedModel[],
  statuses: Record<string, PeerState>,
) {
  const grant = peerGrant(model);
  if (!grant) return;
  const entry = ms.find((m) => m.ID === model);
  const status = entry ? (statuses[model] ?? "checking") : "removed";
  return {
    grant,
    demo: isDemo(model),
    name: entry?.Name || model.split("/").slice(5).join("/") || "远端模型",
    source: entry?.Source.Label || "远端 · " + grant.slice(0, 8),
    text: peerLabels[status],
    ready: status === "ready" && !entry?.Hidden,
  };
}
