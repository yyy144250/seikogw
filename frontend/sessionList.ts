import type { SessionQuery, SessionSummary } from "./sessionCenter";

export const sessionFields = {
  Client: "客户端",
  Model: "模型",
  Project: "项目",
};

export function activeSessionFields(q: SessionQuery) {
  return (Object.keys(sessionFields) as (keyof typeof sessionFields)[]).filter(
    (key) => q[key],
  );
}

// Applying a filter starts a new list. Never import pagination or the
// identity of a linked request into this query.
export function sessionSearch(q: SessionQuery) {
  const next: SessionQuery = {};
  const search = q.Search?.trim();
  if (search) next.Search = search;
  if (q.Issues) next.Issues = true;
  for (const key of activeSessionFields(q)) next[key] = q[key];
  return next;
}

export function sessionFacts(r: SessionSummary) {
  const issues = [
    r.Failed && "失败 " + r.Failed,
    r.Uncertain && "未确认 " + r.Uncertain,
  ]
    .filter(Boolean)
    .join(" · ");
  return {
    issues,
    tokens: !r.Known
      ? "用量未知"
      : (r.Known < r.Count ? "部分 " : "") +
        r.Tokens.toLocaleString() +
        " Token",
    coverage: r.Priced ? `${r.Priced}/${r.Count} 次计价` : "",
  };
}
