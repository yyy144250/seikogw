// ModelEvidence.tsx：展示某个模型最近一次探测结果，区分原生成功和转换后成功。
import { useEffect, useState } from "react";
import { api } from "./desktop";
import type { Call } from "./history";

// 按实际命中的供应商和上游模型分组，避免把同名模型或路由别名的记录混在一起。
export function useEvidence(provider: number) {
  const [events, set] = useState<Call[]>([]);
  const [failed, fail] = useState(false);
  useEffect(() => {
    let active = true;
    api()
      .History()
      .then((rows) => {
        if (active) {
          set(rows);
          fail(false);
        }
      })
      .catch(() => {
        if (active) {
          set([]);
          fail(true);
        }
      });
    return () => {
      active = false;
    };
  }, [provider]);
  const groups = new Map<string, Call[]>();
  for (const r of events) {
    if (
      (provider !== 0 && r.Provider !== provider) ||
      r.Status < 200 ||
      r.Status >= 300
    )
      continue;
    const id = JSON.stringify([r.Provider, r.Upstream || r.Model]);
    if (!groups.has(id)) groups.set(id, []);
    groups.get(id)!.push(r);
  }
  return { groups, failed };
}
export function ModelEvidence({
  calls,
  failed,
  model,
  url,
}: {
  calls: Call[];
  failed: boolean;
  model: string;
  url: string;
}) {
  const hy =
    url.replace(/\/+$/, "") === "https://tokenlink.woa.com/openapi/v1" &&
    ["hy4", "hy4-flash"].includes(model);
  const tags = [
    hy && "文档窗口 1024K",
    calls.some((r) => r.Protocol && r.Protocol !== r.Path) && "协议转换",
    calls.some((r) => r.Path === "/v1/responses") && "Responses 入口",
    calls.some((r) => r.Path === "/v1/chat/completions") && "Chat",
    calls.some((r) => r.Path === "/v1/messages") && "Messages 入口",
    calls.some((r) => r.Tools?.length) && "含工具结果",
    calls.some((r) => r.Reasoning > 0) && "推理用量",
    calls.some((r) => r.Cached > 0) && "缓存命中",
  ].filter(Boolean);
  return (
    <div className="grow">
      <b>{model}</b>
      <small className="evidence">
        {[
          ...tags,
          failed
            ? "历史不可用"
            : calls.length
              ? calls.length + " 次成功"
              : "暂无成功记录",
        ].map((t) => t && <span key={String(t)}>{t}</span>)}
      </small>
    </div>
  );
}
