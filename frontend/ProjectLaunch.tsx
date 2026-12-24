import { useState } from "react";
import { FolderOpen } from "lucide-react";
import { api } from "./desktop";
import { Panel } from "./Panel";
import { LauncherStatus } from "./LauncherStatus";
import type { DesktopUI } from "./useDesktop";

export function ProjectLaunch({
  ui,
  revision,
}: {
  ui: DesktopUI;
  revision: string;
}) {
  const [confirm, setConfirm] = useState<"launch" | "unlink">();
  const latest = ui.state?.LatestProject;
  const [selected, setSelected] = useState("");
  return (
    <>
      <div className="row key">
        <FolderOpen size={16} aria-hidden="true" />
        <div className="grow">
          <b>专属项目终端</b>
          <small>
            {latest
              ? "最近启动 · " + (latest.Project || "已解除关联")
              : "选择目录，将新终端的用量计入项目"}
          </small>
        </div>
        {latest?.Project && (
          <button
            className="bare"
            disabled={ui.busy}
            onClick={() => {
              setSelected(latest.Entry.Revision || "");
              setConfirm("unlink");
            }}
          >
            解除关联
          </button>
        )}
        <button
          disabled={ui.busy || !ui.state?.Active}
          onClick={() => setConfirm("launch")}
        >
          按项目启动
        </button>
      </div>
      {latest && <LauncherStatus entry={latest.Entry} ui={ui} />}
      {confirm === "launch" && (
        <Panel title="启动专属项目终端" close={() => setConfirm(undefined)}>
          <p>
            仅关联这次新开的 Codex CLI
            入口。普通启动、其他终端及原有记录保持不变。手动绑定的任务优先。
          </p>
          <p>
            保留项目名、本机标识及绑定时的 Git
            提交号（如有）。不记录目录路径。切换工作目录后，入口归属不会自动变化，请重新按项目启动。
          </p>
          <button
            className="primary"
            disabled={ui.busy}
            onClick={() => {
              setConfirm(undefined);
              ui.run(() => api().OpenProjectClient("codex", revision));
            }}
          >
            选择目录并启动
          </button>
        </Panel>
      )}
      {confirm === "unlink" && (
        <Panel title="解除这次启动的关联？" close={() => setConfirm(undefined)}>
          <p>
            该入口过去和后续的请求将取消项目归属，手动绑定的任务不受影响。终端将继续运行。
          </p>
          <button
            disabled={ui.busy || !selected}
            onClick={() => {
              setConfirm(undefined);
              ui.run(() => api().Project("launcher:" + selected, true));
            }}
          >
            确认解除
          </button>
        </Panel>
      )}
    </>
  );
}
