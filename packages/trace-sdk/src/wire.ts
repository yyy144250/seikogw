export type Status = "ok" | "error" | "canceled" | "unknown";

export interface Usage {
  input: number;
  output: number;
  cached?: number;
  reasoning?: number;
}

export interface Model {
  model: string;
  provider: string;
}

export interface Span extends Partial<Model> {
  id: string;
  parentId?: string;
  name: string;
  kind: "step" | "tool" | "model";
  status: Status;
  startMs: number;
  durationMs: number;
  requestId?: string;
  usage?: Usage;
}

export interface Run {
  version: 1;
  app: string;
  environment: string;
  traceId: string;
  name: string;
  status: Status;
  startedAt: number;
  durationMs: number;
  spans: Span[];
  dropped?: number;
}

const secret = /(?:^|[^a-z0-9])(?:sk-|bearer |authorization:)|[0-9a-f]{64}/i;

export function validKey(value: string): boolean {
  return typeof value === "string" && /^[a-zA-Z0-9][a-zA-Z0-9._-]{0,63}$/.test(value)
    && !secret.test(value);
}

export function validName(value: string): boolean {
  return typeof value === "string" && /^[\p{L}\p{N}._: /-]{1,96}$/u.test(value)
    && !secret.test(value) && !/^[ /]|[ /]$|\.\.|\/\/|:\//.test(value);
}

export function validStatus(value: Status): boolean {
  return ["ok", "error", "canceled", "unknown"].includes(value);
}

export function failure(error: unknown): Status {
  return error instanceof Error && (error.name === "AbortError" || error.constructor?.name === "APIUserAbortError")
    ? "canceled" : "error";
}

// Build a fresh object from approved counters. TypeScript alone cannot prevent extra fields.
export function counters({input, output, cached, reasoning}: Usage): Usage | undefined {
  function count(value: number) {
    return Number.isInteger(value) && value >= 0 && value <= 1e9;
  }
  if (!count(input) || !count(output)) return;
  const usage: Usage = {input, output};
  if (cached !== undefined && count(cached) && cached <= input) usage.cached = cached;
  if (reasoning !== undefined && count(reasoning) && reasoning <= output) usage.reasoning = reasoning;
  return usage;
}
