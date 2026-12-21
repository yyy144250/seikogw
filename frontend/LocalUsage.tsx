import { useState } from "react";
import { api } from "./desktop";
import type { Call } from "./history";
type Quota = {
  used_percent: number;
  window_minutes: number;
  resets_at: number;
};
export type Snapshot = {
  Rows: Call[] | null;
  Limits: { Primary: Quota | null; Secondary: Quota | null };
  At: number;
  Skipped: number;
};
export function LocalUsage({
  snap,
  change,
}: {
  snap: Snapshot | null;
  change: (s: Snapshot | null) => void;
}) {
  const [error, fail] = useState(""),
    [busy, wait] = useState(false);
  async function pick() {
    wait(true);
    fail("");
    try {
      const s = await api().CodexSnapshot();
      if (s) change(s);
    } catch (e) {
      fail(String(e));
    } finally {
      wait(false);
    }
  }
  return (
    <article>
      <div className="row">
        <h2 className="grow">Codex · 单次授权</h2>
        {snap && (
          <button disabled={busy} onClick={() => change(null)}>
            清除快照
          </button>
        )}
        <button className="primary" disabled={busy} onClick={pick}>
          {busy ? "正在解析…" : snap ? "重新选择文件" : "选择 JSONL 会话"}
        </button>
      </div>
      <p>
        只读所选文件。仅在当前用量页保留统计，不保存正文，不写入数据库，不与网关相加。离开页面即清除。
      </p>
      {error && <p className="error">{error}</p>}
      {snap && (
        <>
          <small>
            用量记录 {snap.Rows?.length ?? 0} 条 · 跳过 {snap.Skipped}{" "}
            条异常或不完整记录 · 订阅用量不折算 API 账单
          </small>
          {snap.At > 0 ? (
            <>
              <h3>额度快照 · {new Date(snap.At).toLocaleString()}</h3>
              <div className="quotas">
                {[snap.Limits.Primary, snap.Limits.Secondary].map((w, i) => {
                  if (!w) return null;
                  const m = w.window_minutes,
                    reset = w.resets_at * 1000;
                  return (
                    <div key={i}>
                      <b>
                        {m % 1440 === 0
                          ? m / 1440 + " 天"
                          : m % 60 === 0
                            ? m / 60 + " 小时"
                            : m + " 分钟"}{" "}
                        · 已用 {w.used_percent}%
                      </b>
                      <progress max={100} value={w.used_percent} />
                      <small>
                        {!reset
                          ? "未知重置时间"
                          : (reset <= Date.now()
                              ? "快照已过期 · "
                              : "预计重置 · ") +
                            new Date(reset).toLocaleString()}
                      </small>
                    </div>
                  );
                })}
              </div>
              <small>
                以文件记录时为准，非实时查询，时间筛选仅影响下方用量。
              </small>
            </>
          ) : (
            <p>此文件未报告可用的额度窗口。</p>
          )}
        </>
      )}
    </article>
  );
}
