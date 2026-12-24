import { useState, useEffect } from "react";
import { api, type PublishedModel } from "./desktop";
import { peerGrant, type PeerState } from "./remoteTask";

// Poll once per grant even if several tasks use it. Directory polling creates
// fresh objects, so only the actual set of IDs should restart these checks.
export function useRemoteChecks(directory: PublishedModel[], enabled: boolean) {
  const [statuses, set] = useState<Record<string, PeerState>>({});
  const [revision, refresh] = useState(0);
  const key = enabled
    ? directory
        .map((m) => m.ID)
        .filter(peerGrant)
        .sort()
        .join("\n")
    : "";
  useEffect(() => {
    if (!key) return;
    const reconnect = () => refresh((n) => n + 1);
    window.addEventListener("online", reconnect);
    window.addEventListener("focus", reconnect);
    return () => {
      window.removeEventListener("online", reconnect);
      window.removeEventListener("focus", reconnect);
    };
  }, [key]);
  useEffect(() => {
    let live = true;
    let timer: number;
    if (!key) set({});
    if (!key) return;
    async function check() {
      await Promise.all(
        key.split("\n").map(async (id) => {
          let state: PeerState;
          try {
            state = await api().CheckRemoteModel(id);
          } catch {
            state = "offline";
          }
          if (live) set((old) => ({ ...old, [id]: state }));
        }),
      );
      if (live) timer = window.setTimeout(check, 15000);
    }
    check();
    return () => {
      live = false;
      clearTimeout(timer);
    };
  }, [key, revision]);
  return { statuses, recheck: () => refresh((n) => n + 1) };
}
