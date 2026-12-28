export type TraceScope = { app: string; environment: string };
export const statuses = {
  ok: "成功",
  error: "失败",
  canceled: "已取消",
  unknown: "未知",
};
export const kinds = { step: "步骤", tool: "工具", model: "模型" };
export type TraceStatus = keyof typeof statuses;

export type TraceSpan = {
  id: string;
  parentId?: string;
  name: string;
  kind: keyof typeof kinds;
  status: TraceStatus;
  startMs: number;
  durationMs: number;
  provider?: string;
  model?: string;
  requestId?: string;
  usage?: {
    input: number;
    output: number;
    cached?: number;
    reasoning?: number;
  };
  price?: { input: number; cached: number; output: number };
  costUsd?: number;
};

export type TraceRun = TraceScope & {
  version: 1;
  traceId: string;
  name: string;
  status: TraceStatus;
  startedAt: number;
  durationMs: number;
  dropped?: number;
  spans: TraceSpan[];
};

// The collector validates parent IDs but accepts children before their parents.
// Use the run's clock for every bar, including parallel siblings.
export function waterfall({ spans, durationMs }: TraceRun) {
  const children = new Map<string, TraceSpan[]>();
  for (const span of [...(spans ?? [])].sort((a, b) => a.startMs - b.startMs)) {
    const key = span.parentId ?? "";
    const group = children.get(key) ?? [];
    group.push(span);
    children.set(key, group);
  }
  const rows: {
    span: TraceSpan;
    depth: number;
    parent?: number;
    left: number;
    width: number;
  }[] = [];
  function visit(id: string, depth: number, parent?: number) {
    for (const span of children.get(id) ?? []) {
      rows.push({
        span,
        depth,
        parent,
        left: durationMs ? (100 * span.startMs) / durationMs : 0,
        width: durationMs ? (100 * span.durationMs) / durationMs : 0,
      });
      visit(span.id, depth + 1, rows.length);
    }
  }
  visit("", 0);
  return rows;
}

export function dollars(cost?: number) {
  if (cost == null) return "—";
  if (cost > 0 && cost < 0.000001) return "<$0.000001";
  return (
    "$" +
    cost.toLocaleString("en-US", {
      minimumFractionDigits: 2,
      maximumFractionDigits: 6,
    })
  );
}
export function elapsed(ms: number) {
  return ms < 1000
    ? Math.round(ms) + " ms"
    : (ms / 1000).toLocaleString("zh-CN", { maximumFractionDigits: 3 }) + " 秒";
}

export function modelCost(span: TraceSpan) {
  if (span.costUsd != null) return dollars(span.costUsd);
  if (!span.usage) return "用量未上报";
  if (!span.price) return "未配置单价";
  return "缓存量未知，无法计价";
}
