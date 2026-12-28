import { Agent, request } from "node:http";
import type { Run } from "./wire.js";

export interface Delivery {
  sent: number;
  failed: number;
  dropped: number;
}

export function exporter(endpoint: string, token: string | undefined) {
  if (!/^http:\/\/(127\.0\.0\.1|\[::1\])(:[0-9]{1,5})?\/?$/.test(endpoint)) {
    throw new Error("SEIKO_TRACE_ENDPOINT must be an HTTP loopback origin");
  }
  if (!token || !/^[0-9a-f]{64}$/.test(token)) throw new Error("Invalid SEIKO_TRACE_TOKEN");
  const url = new URL("/v1/runs", endpoint);
  // Keep local write credentials away from the application's model proxy.
  const direct = new Agent({keepAlive: false});
  const pending = new Set<Promise<void>>();
  const stats: Delivery = {sent: 0, failed: 0, dropped: 0};

  // No redirects, response buffering or unbounded queues. Never log response or request bodies.
  function send(body: string): Promise<boolean> {
    return new Promise(resolve => {
      const req = request(url, {
        method: "POST", agent: direct,
        signal: AbortSignal.timeout(1500),
        headers: {
          Authorization: "Bearer " + token,
          "Content-Type": "application/json",
          "Content-Length": Buffer.byteLength(body)
        }
      }, res => {
        resolve(res.statusCode === 201 || res.statusCode === 200);
        res.destroy();
      });
      req.on("error", () => resolve(false));
      req.end(body);
    });
  }

  return {
    submit(run: Run | undefined) {
      if (!run || pending.size >= 16 || run.durationMs > 86_400_000) {
        stats.dropped++;
        return;
      }
      const body = JSON.stringify(run);
      if (body.includes(token!) || Buffer.byteLength(body) > 256 * 1024) {
        stats.dropped++;
        return;
      }
      const task = send(body).catch(() => false).then(ok => {
        if (ok) stats.sent++;
        else stats.failed++;
        pending.delete(task);
      });
      pending.add(task);
    },
    async flush(): Promise<Delivery> {
      await Promise.all(pending);
      return {...stats};
    }
  };
}
