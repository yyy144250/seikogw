// RestartCodex.tsx：在配置变更后请求重启 Codex，让新模型目录生效。
import { useRef } from "react";
import type { DesktopUI } from "./useDesktop";
import { api } from "./desktop";

export function RestartCodex({
  ui,
  revision,
}: {
  ui: DesktopUI;
  revision: string;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  return (
    <>
      <button disabled={ui.busy} onClick={() => ref.current?.showModal()}>
        重启 Codex
      </button>
      <dialog ref={ref} className="restartDialog" aria-label="重启 Codex">
        <h2>退出并重新打开 Codex？</h2>
        <p>
          正在执行的任务可能中断。保存工作后再继续。若退出超时，SeikoGW
          不会强制结束进程。
        </p>
        <div className="row end">
          <button autoFocus onClick={() => ref.current?.close()}>
            取消
          </button>
          <button
            className="primary"
            onClick={() => {
              ref.current?.close();
              ui.run(
                () => api().RestartCodex(revision),
                "已请求打开 Codex，请新建会话验证",
              );
            }}
          >
            退出并重开
          </button>
        </div>
      </dialog>
    </>
  );
}
