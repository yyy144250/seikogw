// LocalUsage.tsx：让用户选择 Codex 会话文件，展示本次快照中的用量和额度，不写入数据库。
import { useState } from "react";
import { api } from "./desktop";
import type { Call } from "./history";
type Quota = {
  used_percent: number; // 已用百分比
  window_minutes: number; // 窗口长度，分钟
  resets_at: number; // 重置时间，Unix 秒
};
export type Snapshot = {
  Totals: {Input:number;Output:number;Known:number};
  Rows: Call[] | null; // 去重后的用量记录
  Limits: { Primary: Quota | null; Secondary: Quota | null }; // 最近一次有效额度
  At: number; // 额度快照时间
  Files: number; // 实际读取的文件数
  Failed: number; // 读取失败的文件数
  Duplicates: number; // 因累计用量重复而跳过的行数
  Skipped: number; // 无法识别的行数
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
          {busy ? "正在解析…" : snap ? "重新选择文件" : "选择会话（可多选）"}
        </button>
      </div>
      <p>
        按住 ⌘
        可多选文件。仅在当前用量页保留统计，不保存正文，不写入数据库，不与网关相加。离开页面即清除。
      </p>
      {error && <p className="error">{error}</p>}
      {snap && (
        <>
          <small>
            快照共 {(snap.Totals.Input+snap.Totals.Output).toLocaleString()} Token · 已导入 {snap.Files} 个文件 · 未导入 {snap.Failed}{" "}
            个（同名或无法读取） · 用量 {snap.Rows?.length ?? 0} 条 · 去重{" "}
            {snap.Duplicates} 条 · 异常或不完整 {snap.Skipped} 条
          </small>
          {snap.At > 0 ? (
            <>
              <details open>
                <summary>
                  最新额度快照 · {new Date(snap.At).toLocaleString()}
                </summary>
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
                          · 已用 {w.used_percent}% · 剩余{" "}
                          {Math.max(0, 100 - w.used_percent).toFixed(1)}%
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
              </details>
            </>
          ) : (
            <p>此文件未报告可用的额度窗口。</p>
          )}
        </>
      )}
    </article>
  );
}
