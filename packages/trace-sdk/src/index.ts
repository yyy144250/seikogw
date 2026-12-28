import { AsyncLocalStorage } from "node:async_hooks";
import { randomBytes } from "node:crypto";
import { exporter } from "./exporter.js";
import { instrument } from "./openai.js";
import { counters, failure, validKey, validName, validStatus } from "./wire.js";
import type { Model, Run, Span, Status, Usage } from "./wire.js";

export type { Model, Status, Usage } from "./wire.js";
export type { Delivery } from "./exporter.js";

export interface TraceOptions {
  app: string;
  environment: string;
  endpoint?: string;
  token?: string;
}

export interface RunHandle {
  readonly traceId: string;
  setStatus(status: Status): void;
}

export interface SpanHandle {
  setStatus(status: Status): void;
}

export interface ModelHandle extends SpanHandle {
  setUsage(usage: Usage): void;
  setRequestId(id: string): void;
}

interface Context {
  run: Run;
  elapsed(): number;
  closed(): boolean;
  parentId?: string;
}

type Job<T, Handle> = (handle: Handle) => T | Promise<T>;

function id(bytes: number): string {
  const value = randomBytes(bytes).toString("hex");
  return /^0+$/.test(value) ? id(bytes) : value;
}

function finish(run: Run) {
  const requests = new Set<string>();
  const skipped = new Map<string, string | undefined>();
  // A parent is always appended before its children. Preserve that order even when
  // concurrent requests finish out of order, and keep children of duplicate calls.
  run.spans = run.spans.filter(span => {
    if (span.parentId && skipped.has(span.parentId)) span.parentId = skipped.get(span.parentId);
    if (span.requestId && requests.has(span.requestId)) {
      skipped.set(span.id, span.parentId);
      run.dropped = (run.dropped ?? 0) + 1;
      return false;
    }
    if (span.requestId) requests.add(span.requestId);
    // Detached work may still be pending when the business run ends.
    if (span.durationMs < 0) {
      span.durationMs = run.durationMs - span.startMs;
      span.status = "unknown";
    }
    return true;
  });
}

export function createTracer(options: TraceOptions) {
  const {
    app, environment,
    endpoint = process.env.SEIKO_TRACE_ENDPOINT ?? "http://127.0.0.1:4319",
    token = process.env.SEIKO_TRACE_TOKEN
  } = options;
  if (!validKey(app) || !validKey(environment)) throw new Error("Invalid trace app or environment");
  const output = exporter(endpoint, token);
  const storage = new AsyncLocalStorage<Context | undefined>();

  async function trace<T>(name: string, job: Job<T, RunHandle>): Promise<T> {
    const start = performance.now();
    const run: Run = {
      version: 1, app, environment, traceId: id(16), name, status: "unknown",
      startedAt: Date.now(), durationMs: 0, spans: []
    };
    let closed = false;
    const context = { run, elapsed: () => Math.floor(performance.now() - start), closed: () => closed };
    const record = validName(name);
    try {
      return await storage.run(record ? context : undefined, job, {
        traceId: run.traceId,
        setStatus(status) { if (validStatus(status)) run.status = status; }
      });
    } catch (error) {
      run.status = failure(error);
      throw error;
    } finally {
      closed = true;
      run.durationMs = context.elapsed();
      finish(run);
      output.submit(record ? run : undefined);
    }
  }

  function begin(name: string, kind: Span["kind"], info?: Model) {
    const context = storage.getStore();
    if (!context || context.closed()) return;
    const { run, elapsed, parentId } = context;
    if (run.spans.length >= 256 || !validName(name)
      || (kind === "model" && (!info || !validName(info.model) || !validKey(info.provider)))) {
      run.dropped = (run.dropped ?? 0) + 1;
      return;
    }
    const span: Span = {
      id: id(8), name, kind, parentId, status: "unknown", startMs: elapsed(), durationMs: -1
    };
    if (info) {
      span.provider = info.provider;
      span.model = info.model;
    }
    run.spans.push(span);
    let selected: Status | undefined;
    const handle: ModelHandle = {
      setStatus(status) { if (validStatus(status)) selected = status; },
      setUsage(value) { if (info && value) span.usage = counters(value); },
      setRequestId(value) {
        if (info && typeof value === "string"
          && /^[a-f0-9]{8}-(?:[a-f0-9]{4}-){3}[a-f0-9]{12}$/.test(value)) span.requestId = value;
      }
    };
    return {
      handle,
      child: {...context, parentId: span.id},
      end(status: Status = selected ?? "ok") {
        if (span.durationMs >= 0) return;
        span.status = status;
        span.durationMs = elapsed() - span.startMs;
      }
    };
  }

  async function execute<T>(name: string, kind: Span["kind"], job: Job<T, ModelHandle>, info?: Model): Promise<T> {
    const step = begin(name, kind, info);
    if (!step) return job({setStatus() {}, setUsage() {}, setRequestId() {}});
    try {
      const result = await storage.run(step.child, job, step.handle);
      step.end();
      return result;
    } catch (error) {
      step.end(failure(error));
      throw error;
    }
  }

  return {
    trace,
    span<T>(name: string, job: Job<T, SpanHandle>) {
      return execute(name, "step", job);
    },
    tool<T>(name: string, job: Job<T, SpanHandle>) {
      return execute(name, "tool", job);
    },
    model<T>(name: string, info: Model, job: Job<T, ModelHandle>) {
      return execute(name, "model", job, info);
    },
    openaiFetch(base: typeof fetch = globalThis.fetch, provider = "openai"): typeof fetch {
      if (!validKey(provider)) throw new Error("Invalid trace provider");
      return instrument(base, () => storage.getStore()?.closed() === false,
        (name, model) => begin(name, "model", {provider, model}));
    },
    flush: output.flush
  };
}
