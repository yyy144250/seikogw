import { useState, type ReactNode } from "react";
import { Sparkles } from "lucide-react";
import { BriefPanel } from "./Brief";
import { sessionTitle, type SessionSummary } from "./sessionCenter";
import {
  MAX_SESSIONS,
  sessionAnalysis,
  toggleSession,
  type SessionSelection,
} from "./sessionSelection";
import "./styles/sessionPicker.css";

export function useSessionSelection(snapshot?: number) {
  const [picked, set] = useState<SessionSelection>();
  const [preview, show] = useState<ReturnType<typeof sessionAnalysis>>();
  const selected = picked?.snapshot === snapshot ? picked : undefined;
  const count = selected?.items.length ?? 0;
  const clear = () => set(undefined);

  function row(item: SessionSummary, button: ReactNode) {
    const checked = selected?.items.some((s) => s.key === item.Key) ?? false;
    const full = !checked && count >= MAX_SESSIONS;
    const title = sessionTitle(item);
    return (
      <div className="sessionPickRow" data-checked={checked} key={item.Key}>
        <label
          className="sessionPick"
          title={full ? "已达上限，请先取消勾选一个会话" : "选择会话进行分析"}
        >
          <input
            type="checkbox"
            aria-label={"选择会话 " + title}
            disabled={!snapshot || full}
            checked={checked}
            onChange={() =>
              set((prev) =>
                toggleSession(prev, snapshot ?? 0, { key: item.Key, title }),
              )
            }
          />
        </label>
        {button}
      </div>
    );
  }

  return {
    row,
    clear,
    controls: selected && (
      <div className="sessionSelection">
        <span role="status" className="grow">
          已选 {count} / {MAX_SESSIONS} 个会话
        </span>
        <button className="bare" onClick={clear}>
          清空
        </button>
        <button
          className="primary"
          onClick={(e) => {
            e.currentTarget.focus({ preventScroll: true });
            show(sessionAnalysis(selected));
          }}
        >
          <Sparkles />
          {count > 1 ? "分析所选" : "分析会话"}
        </button>
      </div>
    ),
    panel: preview && <BriefPanel {...preview} close={() => show(undefined)} />,
  };
}
