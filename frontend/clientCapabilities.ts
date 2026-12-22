export type LauncherSpec = { ID: string; Name: string; Protocol: string };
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
