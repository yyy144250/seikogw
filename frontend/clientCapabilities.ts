// clientCapabilities.ts：按当前网关开放的协议过滤可接入的启动器。
export type LauncherSpec = {
  ID: string; // 客户端标识，例如 codex、claude
  Name: string; // 显示名
  Protocol: string; // 该客户端需要的网关协议
};
export function available(launchers: LauncherSpec[], protocols: string[]) {
  return launchers.filter((c) => protocols.includes(c.Protocol));
}

import type { PublishedModel } from "./desktop";
export function choicesFor(ms: PublishedModel[], protocol: string) {
  return ms
    .filter(
      (m) =>
        !m.Hidden &&
        (protocol === "messages"
          ? m.Messages
          : protocol === "responses"
            ? m.Responses
            : protocol === "chat" && m.Chat),
    )
    .map((m) => m.ID);
}
