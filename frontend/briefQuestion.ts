import type { BriefPreview } from "./Brief";

export const MAX_QUESTION = 400;

export function questionError(q: string) {
  if (Array.from(q).length > MAX_QUESTION)
    return "问题超过 400 字，请缩短后再分析。";
  if (
    /[\u0000-\u0008\u000b\u000c\u000e-\u001f\u007f-\u009f\u061c\u200e\u200f\u202a-\u202e\u2066-\u2069\ud800-\udfff]/u.test(
      q,
    )
  )
    return "问题含有隐藏控制字符，请删除后再试。";
  return "";
}

// The host reserves space for the question before limiting evidence. Avoid
// re-reading every session on each keystroke. Before any send the host
// rebuilds the entire preview and matchesPlan verifies the exact content.
export function withQuestion(
  data: BriefPreview,
  question: string,
): BriefPreview {
  if (!question) return data;
  const split = data.Text.indexOf("\n");
  return {
    ...data,
    Text: question + (split < 0 ? "" : data.Text.slice(split)),
  };
}
