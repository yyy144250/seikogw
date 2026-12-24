import type { Call } from "./history";

const allowed = new Set([
  "none",
  "minimal",
  "low",
  "medium",
  "high",
  "xhigh",
  "max",
  "ultra",
  "persistent",
  "unset",
  "other",
  "unknown",
]);
const protocols = new Set([
  "/v1/responses",
  "/v1/messages",
  "/v1/chat/completions",
]);
const effort = (value: string) => (allowed.has(value) ? value : "other");

// Use an allowlist so future additions to Call or Attempt stay on this device.
export function exportTrace(wire: NonNullable<Call["Wire"]>) {
  if (!wire.Attempts?.length || wire.Attempts.length > 32)
    throw Error("缺少路径");
  return JSON.stringify({
    Version: 1,
    Inbound: effort(wire.Inbound),
    Truncated: !!wire.Truncated,
    Attempts: wire.Attempts.map((a) => {
      if (
        !protocols.has(a.Protocol) ||
        !Number.isInteger(a.Status) ||
        (a.Status !== 0 && (a.Status < 100 || a.Status > 599))
      )
        throw Error("无法导出该路径");
      return {
        Protocol: a.Protocol,
        Effort: effort(a.Effort),
        Status: a.Status,
        Fallback: !!a.Fallback,
        Relay: !!a.Relay,
      };
    }),
  });
}
