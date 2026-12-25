import type { BriefPreview } from "./Brief";

type Part = { text: string; link?: string };
type Section = { title: string; parts: Part[] };
type Reply = { sections: Section[]; warning: string };
const titles = ["观察", "可能原因", "缺失证据", "下一步"];

// Plain text is sufficient. Only local evidence references from this preview
// can be interactive. Never render HTML or turn a URL into an action.
export function modelReply(
  answer: string,
  preview: Pick<BriefPreview, "Keys" | "Links">,
): Reply {
  const plain = answer
    .replace(/[\u061c\u200e\u200f\u202a-\u202e\u2066-\u2069]/gu, "�")
    .trim();
  const malformed: Reply = {
    sections: [{ title: "", parts: [{ text: plain }] }],
    warning: "无法定位引用，请对照发送内容核查。",
  };
  const markup = /<\/?[a-z!]|\]\s*\(/iu.test(plain);
  let invalid = false;
  let cited = false;
  // Keep the previous four-line response format readable, without requiring it.
  const legacy = plain.startsWith("【观察】");
  const lines = legacy ? plain.split(/\r?\n/u) : [plain];
  if (legacy && lines.length !== titles.length) return malformed;
  const sections: Section[] = [];
  for (const [index, line] of lines.entries()) {
    const title = legacy ? titles[index] : "";
    const label = legacy ? "【" + title + "】" : "";
    const content = line.trim().slice(label.length).trim();
    if (!line.trim().startsWith(label) || !content) return malformed;
    if (markup) {
      sections.push({ title, parts: [{ text: content }] });
      continue;
    }
    const parts = content.split(/(\[[^\]]{0,48}\])/gu).map((text, n): Part => {
      if (n % 2 === 0) return { text };
      const key = text.slice(1, -1);
      if (!/^E[1-9]\d*$/u.test(key) || !preview.Keys.includes(key)) {
        invalid = true;
        return { text };
      }
      if (index === 0) cited = true;
      return preview.Links[key] ? { text, link: key } : { text };
    });
    sections.push({ title, parts });
  }
  if (markup) return { sections, warning: malformed.warning };
  const warnings: string[] = [];
  if (!cited) warnings.push("未引用本次记录，请自行核对。");
  if (invalid) warnings.push("无法识别的引用已保留为文字。");
  return { sections, warning: warnings.join("") };
}
