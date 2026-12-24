import { checkPool, type Check } from "./pool";
import { useState, useEffect } from "react";
import { api, type PublishedModel } from "./desktop";
import { peerGrant, type PeerState } from "./remoteTask";

// Poll once per model even if several tasks use it. Directory polling creates
// fresh objects, so only the actual set of IDs should restart these checks.
export function useRemoteChecks(directory: PublishedModel[], enabled: boolean) {
  const [checks, set] = useState<Record<string, Check>>({});
  const statuses: Record<string, PeerState> = Object.fromEntries(
    Object.entries(checks).map(([id, c]) => [id, c.status]),
  );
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
    set((old) =>
      Object.fromEntries(
        key
          .split("\n")
          .filter((id) => old[id])
          .map((id) => [id, old[id]]),
      ),
    );
    if (!key) return;
    async function check() {
      await checkPool(
        key.split("\n"),
        (id) => api().CheckRemoteModel(id),
        (id, c) => set((old) => ({ ...old, [id]: c })),
        () => live,
      );
      if (live) timer = window.setTimeout(check, 15000);
    }
    check();
    return () => {
      live = false;
      clearTimeout(timer);
    };
  }, [key, revision]);
  return { checks, statuses, recheck: () => refresh((n) => n + 1) };
}
