import { useState } from "react";
import { api } from "./desktop";
import type { Call } from "./history";
import { outcome } from "./activity";

export type FollowResult = {
  State: string;
  Reason: string;
  Until: number;
  Later?: Call | null;
};
export function FollowUp({
  id,
  open,
}: {
  id: string;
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
      set(await api().FollowUp(id));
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
        <button disabled={busy} onClick={check}>
          {busy ? "正在查询…" : result || failed ? "重新核对" : "核对后续调用"}
        </button>
        <small>仅查询此后 7 天内已写入的本机记录</small>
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
