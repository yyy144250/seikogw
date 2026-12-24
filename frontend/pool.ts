import type { PeerState } from "./remoteTask";
export type Check = { status: PeerState; at: number; ms: number };
export async function checkPool(
  ids: string[],
  run: (id: string) => Promise<PeerState>,
  capture: (id: string, v: Check) => void,
  live: () => boolean,
) {
  let next = 0;
  async function worker() {
    while (live() && next < ids.length) {
      const id = ids[next++];
      const started = performance.now();
      let status: PeerState;
      try {
        status = await run(id);
      } catch {
        status = "offline";
      }
      if (live())
        capture(id, {
          status,
          ms: Math.round(performance.now() - started),
          at: Date.now(),
        });
    }
  }
  await Promise.all(Array.from({ length: Math.min(ids.length, 4) }, worker));
}
