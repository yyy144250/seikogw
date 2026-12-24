import { useState } from "react";
import { exportTrace } from "./wireExport";
import { Route } from "lucide-react";
import { Disclosure } from "./Disclosure";
import type { Call } from "./history";

export function label(value: string) {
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

export function WireTrace({
  wire,
  observations,
  expanded,
}: {
  wire: NonNullable<Call["Wire"]>;
  observations?: string[];
  expanded?: boolean;
}) {
  const [note, show] = useState("");
  async function copyTrace() {
    try {
      await window.runtime.ClipboardSetText(exportTrace(wire));
      show("已复制路径摘要");
    } catch {
      show("复制失败，请检查路径与剪贴板");
    }
  }
  if (!wire.Attempts?.length) return null;
  return (
    <Disclosure
      icon={Route}
      open={expanded}
      title="请求路径"
      meta={"入口推理强度 · " + label(wire.Inbound)}
    >
      {wire.Attempts.map((a, i) => {
        const changed =
          ![wire.Inbound, a.Effort].some(
            (v) => v === "unknown" || v === "other",
          ) && wire.Inbound !== a.Effort;
        return (
          <p className="traceStep" key={i}>
            <b>
              {i + 1} · {a.Fallback ? "协议回退" : i ? "再次尝试" : "首次尝试"}
            </b>
            {" · "}
            {a.Protocol}
            {" · "}
            {a.Status ? "HTTP " + a.Status : "未收到响应"}
            {" · "}
            {a.Relay ? "交给远端" : "出站"} {label(a.Effort)}
            {a.Fallback &&
              [405, 501].includes(wire.Attempts?.[i - 1]?.Status ?? 0) && (
                <small>
                  上一次协议返回 {wire.Attempts?.[i - 1]?.Status}
                  ，改用兼容协议再次发送。
                </small>
              )}
            {observations && <small>{observations[i]}</small>}
            {changed && <strong className="bad"> · 与入口不同</strong>}
          </p>
        );
      })}
      {wire.Truncated && <p>仅保留前 32 次尝试。</p>}
      <small>档位来自本机请求字段，无法确认上游实际使用的推理强度。</small>
      <div className="row">
        <button type="button" onClick={copyTrace}>
          复制路径摘要
        </button>
        <small role="status">
          {note || "仅含协议、档位、尝试标记与状态码"}
        </small>
      </div>
    </Disclosure>
  );
}
