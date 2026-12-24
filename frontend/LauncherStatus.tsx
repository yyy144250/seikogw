import { useState } from "react";
import { api } from "./desktop";
import { RequestDetail } from "./RequestDetail";
import { launchLabel, type Entry } from "./launchLabel";
import type { DesktopUI } from "./useDesktop";
import type { Call } from "./history";

export function LauncherStatus({ entry, ui }: { entry: Entry; ui: DesktopUI }) {
  return <Observation key={entry.Revision} entry={entry} ui={ui} />;
}
function Observation({ entry, ui }: { entry: Entry; ui: DesktopUI }) {
  const [detail, open] = useState<Call>();
  const [message, set] = useState("");
  const r = entry.Latest;
  async function inspect() {
    if (!r) return;
    set("读取中…");
    try {
      const { Rows } = await api().Activity({ ID: r.ID });
      if (!Rows[0] || Rows[0].LauncherRevision !== entry.Revision) {
        set("记录尚未写入或已不可用，请稍后重试。");
        return;
      }
      open(Rows[0]);
      set("");
    } catch {
      set("读取失败，请重试。");
    }
  }
  return (
    <div className="row launcherStatus">
      <small className="grow" role="status">
        {r && (
          <>本版最近结束的调用 · 发起于 {new Date(r.At).toLocaleString()} · </>
        )}
        {launchLabel(entry)}
      </small>
      {r && (
        <button
          className="bare"
          disabled={message === "读取中…"}
          onClick={inspect}
        >
          核对请求
        </button>
      )}
      {message && <small>{message}</small>}
      {detail && (
        <RequestDetail
          row={detail}
          provider={ui.rows.find((p) => p.ID === detail.Provider)?.Name}
          close={() => open(undefined)}
        />
      )}
    </div>
  );
}
