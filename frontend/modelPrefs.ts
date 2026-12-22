// modelPrefs.ts：在本机保存模型的星标和隐藏偏好，不写入网关数据库。
// Marks 记录模型的本机偏好。star 表示星标，hide 表示在选择列表中隐藏。
export type Marks = Record<string, "star" | "hide">;
export function readMarks(): Marks {
  try {
    const m = JSON.parse(localStorage.getItem("seiko.modelMarks") || "{}");
    return m && typeof m === "object" ? m : {};
  } catch {
    return {};
  }
}
export function kind(model: string) {
  if (/embed|rerank/i.test(model)) return "向量";
  if (/tts|whisper|audio|transcribe|realtime/i.test(model)) return "音频";
  if (/image|dall-e|sora/i.test(model)) return "图像视频";
  return "其他";
}
export function visibleModels(
  models: string[],
  id: number,
  marks: Marks,
  tab: string,
) {
  const flag = (m: string) => marks[JSON.stringify([id, m])];
  return models
    .filter((m) =>
      tab === "隐藏"
        ? flag(m) === "hide"
        : flag(m) !== "hide" &&
          (tab === "全部" ||
            (tab === "收藏" && flag(m) === "star") ||
            kind(m) === tab),
    )
    .sort((a, b) => Number(flag(b) === "star") - Number(flag(a) === "star"));
}
