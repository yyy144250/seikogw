// common.tsx：供应商图标、预设地址和用量指标等页面共用展示组件。
import hy from "@lobehub/icons-static-svg/icons/hunyuan-color.svg";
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
  ["copilotTencent", buddyURL, buddy, "开发服务", "CodeBuddy 腾讯"],
  [
    "TokenLink",
    "https://tokenlink.woa.com/openapi/v1",
    hy,
    "开发服务",
    "混元 hy4",
  ],
  ["OpenAI", "https://api.openai.com/v1", openai, "模型厂商", "GPT"],
  ["DeepSeek", "https://api.deepseek.com/v1", ds, "模型厂商", "深度求索"],
  [
    "硅基流动",
    "https://api.siliconflow.cn/v1",
    silicon,
    "开发服务",
    "SiliconFlow",
  ],
  [
    "通义千问",
    "https://dashscope.aliyuncs.com/compatible-mode/v1",
    qwen,
    "模型厂商",
    "Qwen 阿里云",
  ],
  ["Moonshot", "https://api.moonshot.cn/v1", moon, "模型厂商", "Kimi 月之暗面"],
  ["Ollama", "http://127.0.0.1:11434/v1", ollama, "本地服务", "本地"],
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
