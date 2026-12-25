import type { BriefPreview } from "./Brief";

type Part = { text: string; link?: string };
type Section = { title: string; parts: Part[] };
type Reply = { sections: Section[]; warning: string };
const titles = ["观察", "可能原因", "缺失证据", "下一步"];

// 只认约定的四行纯文本和本次预览中的编号，不解析 Markdown、HTML 或外部链接。
// 匹配到编号只说明它存在，声明本身始终未经核实。
export function modelReply(
  answer: string,
  preview: Pick<BriefPreview, "Keys" | "Links">,
): Reply {
  const plain = answer.replace(/[\u202a-\u202e\u2066-\u2069]/gu, "�");
  const lines = plain.trim().split(/\r?\n/u);
  const sections: Section[] = [];
  const malformed: Reply = {
    sections: [{ title: "原始文字", parts: [{ text: plain }] }],
    warning: "回答未按约定分成四项，无法定位引用。请对照上方本机摘要核查。",
  };
  if (lines.length !== titles.length) return malformed;

  let invalid = false;
  let observation = false;
  for (const [index, title] of titles.entries()) {
    const label = "【" + title + "】";
    const line = lines[index].trim();
    if (!line.startsWith(label)) return malformed;
    const content = line.slice(label.length).trim();
    if (!content) return malformed;
    const parts = content.split(/(\[[^\]]*\])/gu).map((text, n): Part => {
      if (n % 2 === 0) return { text };
      const key = text.slice(1, -1);
      if (!/^E[1-9]\d*$/u.test(key) || !preview.Keys.includes(key)) {
        invalid = true;
        return { text };
      }
      if (index === 0) observation = true;
      return preview.Links[key] ? { text, link: key } : { text };
    });
    sections.push({ title, parts });
  }
  const warnings: string[] = [];
  if (!observation) warnings.push("观察未引用本次摘要中的有效编号。");
  if (invalid) warnings.push("存在无法识别的引用，已保留为文字。");
  return { sections, warning: warnings.join("") };
}
