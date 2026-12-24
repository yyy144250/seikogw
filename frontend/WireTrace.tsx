import { Route } from "lucide-react";
import { Disclosure } from "./Disclosure";
import type { Call } from "./history";

function label(value: string) {
  switch (value) {
    case "unknown":
      return "无法观察";
    case "other":
      return "未识别档位";
    case "unset":
      return "未指定";
    default:
      return value;
  }
}

export function WireTrace({ wire }: { wire: NonNullable<Call["Wire"]> }) {
  if (!wire.Attempts?.length) return null;
  return (
    <Disclosure
      icon={Route}
      title="请求路径"
      meta={"入口推理强度 · " + label(wire.Inbound)}
    >
      {wire.Attempts.map((a, i) => {
        const changed =
          ![wire.Inbound, a.Effort].some(
            (v) => v === "unknown" || v === "other",
          ) && wire.Inbound !== a.Effort;
        return (
          <p key={i}>
            <b>
              {i + 1} · {a.Fallback ? "协议回退" : i ? "切换线路" : "首次尝试"}
            </b>
            {" · "}
            {a.Protocol}
            {" · "}
            {a.Status ? "HTTP " + a.Status : "未收到响应"}
            {" · "}
            {a.Relay ? "交给远端" : "出站"} {label(a.Effort)}
            {changed && <strong className="bad"> · 与入口不同</strong>}
          </p>
        );
      })}
      {wire.Truncated && <p>仅保留前 32 次尝试。</p>}
      <small>档位来自本机请求字段，无法确认上游实际使用的推理强度。</small>
    </Disclosure>
  );
}
