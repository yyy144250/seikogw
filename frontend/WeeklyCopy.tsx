import { useState } from "react";
import { Copy } from "lucide-react";
import { Panel } from "./Panel";
import type { WeeklyReport } from "./projectWeekly";
import { copyWeekly, weeklyMarkdown } from "./weeklyCopyText";
import "./styles/brief.css";

export function WeeklyCopy({ report }: { report: WeeklyReport }) {
  const [selected, show] = useState<WeeklyReport>();
  return (
    <>
      <button
        type="button"
        aria-haspopup="dialog"
        onClick={(e) => {
          e.currentTarget.focus({ preventScroll: true });
          show(report);
        }}
      >
        <Copy size={15} />
        复制周报
      </button>
      {selected && <Preview report={selected} close={() => show(undefined)} />}
    </>
  );
}

function Preview({
  report,
  close,
}: {
  report: WeeklyReport;
  close: () => void;
}) {
  const [agent, ask] = useState(true);
  const [amounts, include] = useState(false);
  const [status, say] = useState<"busy" | "copied" | "failed">();
  const busy = status === "busy";
  const text = weeklyMarkdown(report, { agent, amounts });
  async function copy() {
    say("busy");
    const ok = await copyWeekly(text, (value) =>
      window.runtime.ClipboardSetText(value),
    );
    say(ok ? "copied" : "failed");
  }
  return (
    <Panel
      title="项目周报 · 脱敏预览"
      close={close}
      scrollKey={text}
      toolbar={
        <div className="panelTools briefBody">
          <div className="row briefTools">
            <div className="sources grow" role="group" aria-label="周报格式">
              {[true, false].map((mode) => (
                <button
                  type="button"
                  key={String(mode)}
                  aria-pressed={agent === mode}
                  disabled={busy}
                  onClick={() => {
                    ask(mode);
                    say(undefined);
                  }}
                >
                  {mode ? "附 Agent 提问" : "仅周报"}
                </button>
              ))}
            </div>
            <label className="briefChoice">
              <input
                type="checkbox"
                checked={amounts}
                disabled={busy}
                onChange={(e) => {
                  include(e.target.checked);
                  say(undefined);
                }}
              />
              包含已计价金额
            </label>
            <button
              className="primary"
              type="button"
              disabled={busy}
              onClick={copy}
            >
              <Copy size={15} />
              {agent ? "复制给 Agent" : "复制 Markdown"}
            </button>
          </div>
          <small role="status">
            {status === "failed"
              ? "复制失败，请手动选中下方全文复制。"
              : status === "copied"
                ? agent
                  ? "已复制，可粘贴给 Agent 继续分析。"
                  : "已复制周报。"
                : "下方是将复制的全文。仅使用临时代号，不含项目原名、编号、路径或账号。不会自动发送。"}
          </small>
        </div>
      }
    >
      <pre className="briefText" tabIndex={0} aria-label="周报 Markdown 全文">
        {text}
      </pre>
    </Panel>
  );
}
