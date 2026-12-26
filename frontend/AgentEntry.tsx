import { lazy, Suspense, useState } from "react";
import { Cable } from "lucide-react";
import { Panel } from "./Panel";

const AgentSettings = lazy(() => import("./AgentSettings"));

export function AgentEntry() {
  const [open, set] = useState(false);
  return (
    <>
      <button
        className="bare"
        onClick={() => set(true)}
        title="在已有对话中随时读最新报告，需持续授权"
      >
        <Cable />
        连接 Agent
      </button>
      {open && (
        <Panel title="连接 Agent · 持续授权" close={() => set(false)}>
          <p>
            只分享一次，可返回「AI 分析」预览并复制。开启 MCP
            后，客户端能随时查询最新报告。
          </p>
          <Suspense fallback={<p>正在打开授权设置…</p>}>
            <AgentSettings />
          </Suspense>
        </Panel>
      )}
    </>
  );
}
