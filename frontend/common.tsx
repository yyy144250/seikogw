import { Boxes, Globe } from "lucide-react";

import openai from "@lobehub/icons-static-svg/icons/openai.svg";
import ds from "@lobehub/icons-static-svg/icons/deepseek-color.svg";
import qwen from "@lobehub/icons-static-svg/icons/qwen-color.svg";
import silicon from "@lobehub/icons-static-svg/icons/siliconcloud-color.svg";
import moon from "@lobehub/icons-static-svg/icons/moonshot.svg";
import ollama from "@lobehub/icons-static-svg/icons/ollama.svg";
import buddy from "@lobehub/icons-static-svg/icons/codebuddy-color.svg";
export const buddyURL = "https://copilot.tencent.com/v2";
export const presets = [
  ["copilotTencent", buddyURL, buddy],
  ["OpenAI", "https://api.openai.com/v1", openai],
  ["DeepSeek", "https://api.deepseek.com/v1", ds],
  ["硅基流动", "https://api.siliconflow.cn/v1", silicon],
  ["通义千问", "https://dashscope.aliyuncs.com/compatible-mode/v1", qwen],
  ["Moonshot", "https://api.moonshot.cn/v1", moon],
  ["Ollama", "http://127.0.0.1:11434/v1", ollama],
];
export function logo(url: string) {
  const found = presets.find(
    (p) => new URL(p[1]).hostname === new URL(url).hostname,
  );
  return found ? <img src={found[2]} /> : <Globe />;
}
export function Switch({
  on,
  toggle,
  label,
}: {
  on: boolean;
  toggle: () => void;
  label: string;
}) {
  return (
    <button aria-label={label} role="switch" aria-checked={on} onClick={toggle}>
      <i />
    </button>
  );
}

export const metrics = (items: [typeof Boxes, string, number | string][]) => (
  <div className="metrics">
    {items.map(([Icon, label, v]) => (
      <article key={label}>
        <i>
          <Icon />
        </i>
        <div>
          <small>{label}</small>
          <strong>{v.toLocaleString()}</strong>
        </div>
      </article>
    ))}
  </div>
);
