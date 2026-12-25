import { useState } from "react";
import { api } from "./desktop";
import type { Call } from "./history";
import { outcome, generationLabel, transportLabel } from "./activity";

export type FollowResult = {
  State: string;
  Reason: string;
  Until: number;
  Later?: Call | null;
};
export function FollowUp({
  row,
  open,
  actions,
}: {
  actions?: React.ReactNode;
  row: Call;
  open: (row: Call) => void;
}) {
  const [result, set] = useState<FollowResult>();
  const [busy, wait] = useState(false);
  const [failed, fail] = useState(false);
  async function check() {
    wait(true);
    fail(false);
    set(undefined);
    try {
      set(await api().FollowUp(row.ID));
    } catch {
      fail(true);
    } finally {
      wait(false);
    }
  }
  const r = result?.Later;
  return (
    <div className="followUp">
      <div className="row">
        <button title="核对线路与条件 · 本机后续 7 天" disabled={busy} onClick={check}>
          {busy ? "正在查询…" : result || failed ? "重新核对" : "核对后续调用"}
        </button>
        {actions}
        {!actions && <small>核对线路与条件 · 本机后续 7 天</small>}
      </div>
      {failed && <p role="alert">无法读取原请求或后续记录，请重试。</p>}
      {result && (
        <div role="status">
          <b
            className={
              result.State === "completed"
                ? "ok"
                : result.State === "failed"
                  ? "bad"
                  : ""
            }
          >
            {result.Reason}
          </b>
          {r && (
            <details>
              <summary>对比两次请求</summary>
              <div className="pair">
                <b>核对条件</b>
                <b>原请求</b>
                <b>后续请求</b>
              </div>
              {Object.entries(facts(row)).map(([key, v]) => {
                const after = facts(r)[key];
                return (
                  <div
                    key={key}
                    className={"pair" + (v !== after ? " changed" : "")}
                  >
                    <small>{key}</small>
                    <span>{v || "未知"}</span>
                    <span>{after || "未知"}</span>
                  </div>
                );
              })}
            </details>
          )}
          {r && (
            <div className="row">
              <small className="grow">
                {new Date(r.At).toLocaleString()} · {r.Upstream || r.Model} ·{" "}
                {outcome(r)}
              </small>
              <button onClick={() => open(r)}>查看后续请求</button>
            </div>
          )}
        </div>
      )}
    </div>
  );
}
function facts(e: Call): Record<string, string | undefined> {
  return {
    客户端: e.Client,
    启动器: e.LauncherRevision?.slice(0, 8),
    入口模型: e.Model,
    实际目标: e.Upstream,
    账号: e.AccountRef,
    供应商: e.Provider ? String(e.Provider) : undefined,
    协议: e.Wire?.Attempts?.map((a) => a.Protocol).join(" → ") || e.Protocol,
    推理: [
      e.Wire?.Inbound,
      ...(e.Wire?.Attempts || []).map((a) => a.Effort),
    ].join(" → "),
    入口输出限制: e.Wire?.OutputLimit,
    协议结束: transportLabel(e),
    生成原因: generationLabel(e.Generation),
    耗时: e.DurationMS > 0 ? Math.round(e.DurationMS) + " ms" : undefined,
    Token: e.Known ? String(e.Input + e.Output) : undefined,
    结果: outcome(e) + " · " + e.Status,
  };
}
