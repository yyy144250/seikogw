import { useState } from "react";
import { ActivityPanel } from "./ActivityPanel";
import { clientName } from "./activity";
import type { DesktopUI } from "./useDesktop";
import { Disclosure } from "./Disclosure";
import { History } from "lucide-react";

export function ClientActivity({ ui }: { ui: DesktopUI }) {
  const [id, select] = useState<string>();
  const entries = [
    "codex",
    "claude",
    "codex-app",
    "codex-login",
    "workbuddy",
    "codebuddy",
    "",
  ];
  return (
    <Disclosure title="各入口最近调用" meta="按授权归属" icon={History}>
      <small>
        按专用入口归属，包含任务请求。CodeBuddy IDE 与 CLI
        共用授权。原生直连不可见，历史共享调用无法补认。
      </small>
      <div className="row entryChoices">
        {entries.map((key) => (
          <button key={key} onClick={() => select(key)}>
            {clientName(key)}
          </button>
        ))}
      </div>
      {ui.state?.Launchers?.length === 0 && <small>当前没有可用启动器。</small>}
      {id !== undefined && (
        <ActivityPanel
          providers={ui.rows}
          title={clientName(id) + " · 网关调用"}
          query={id ? { Client: id } : { Shared: true }}
          close={() => select(undefined)}
        />
      )}
    </Disclosure>
  );
}
