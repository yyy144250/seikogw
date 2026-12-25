import { useState, useContext } from "react";
import { Navigate } from "./Advice";
import { Page } from "./navigation";
import { api } from "./desktop";
import { FollowUp } from "./FollowUp";
import { RequestDetail } from "./RequestDetail";
import { useReport } from "./Explore";
import type { Call } from "./history";
import { environmentExport } from "./environmentExport";
import type { Check } from "./EnvironmentDiff";

export function EnvironmentActions({ check }: { check: Check }) {
  const nav = useContext(Navigate);
  const [kind, show] = useState("");
  const [message, say] = useState("");
  const [openReview, review] = useState(false);
  const [later, set] = useState<Call>();
  const { data, notice } = useReport(
    check.Request,
    () => api().Activity({ ID: check.Request }),
    openReview,
  );
  const preview = environmentExport(check.Difference.Fields, kind === "json");
  function select(k: string) {
    show(k === kind ? "" : k);
    say("");
  }
  return (
    <>
      <div className="row">
        <button onClick={() => review((v) => !v)} aria-expanded={openReview}>
          复核对照请求
        </button>
        {nav && (
          <button className="bare" onClick={() => nav(Page.clients)}>
            客户端接入 ↗
          </button>
        )}
        <div className="grow" />
        <button
          className="bare"
          aria-pressed={kind === "text"}
          onClick={() => select("text")}
        >
          预览脱敏摘要
        </button>
        <button
          className="bare"
          aria-pressed={kind === "json"}
          onClick={() => select("json")}
        >
          JSON
        </button>
      </div>
      {openReview && (
        <>
          {notice}
          {data?.Rows[0] ? (
            <FollowUp row={data.Rows[0]} open={set} />
          ) : (
            data && <small>对照请求已不可用</small>
          )}
          {later && (
            <RequestDetail secondary row={later} close={() => set(undefined)} />
          )}
        </>
      )}
      {kind && (
        <>
          <small>
            以下为全部导出内容，仅含差异分类、协议、档位和结果。账号、模型名与请求编号均省略。
          </small>
          <pre className="environmentPreview">{preview}</pre>
          <div className="row">
            <button
              disabled={message === "已复制"}
              onClick={async () => {
                try {
                  await window.runtime.ClipboardSetText(preview);
                  say("已复制");
                } catch {
                  say("复制失败，请手动选取摘要。");
                }
              }}
            >
              复制{kind === "json" ? " JSON" : "摘要"}
            </button>
            <small role="status">{message}</small>
          </div>
        </>
      )}
    </>
  );
}
