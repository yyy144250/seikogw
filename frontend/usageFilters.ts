import type { Query } from "./activity";

export const exactFields = {
  ID: "请求 ID",
  Task: "任务 ID",
  Project: "项目",
  Client: "客户端标识",
};
export type ExactField = keyof typeof exactFields;

// 精确查找跨越历史分页，只继承所选时间范围，不带入当前页的状态码和分组。
export function exactLookup(
  field: ExactField,
  input: string,
  from: number,
  until: number,
) {
  const text = input.trim();
  if (!text || !(from < until)) return;
  const query: Query = {
    [field]: field === "Client" ? text.toLowerCase() : text,
    From: from,
    Until: Number.isFinite(until) ? until : 0,
  };
  return { title: exactFields[field] + " 精确匹配 · " + text, query };
}

const dimensions = {
  Session: "会话",
  Project: "项目",
  Client: "客户端",
  AccountRef: "账号",
};
export type UsageFocus = { field: keyof typeof dimensions; key: string };

export function focusLabel({ field, key }: UsageFocus) {
  return (
    dimensions[field] +
    " · " +
    (key || (field === "Project" ? "未归属" : "未识别"))
  );
}
