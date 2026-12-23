import { useEffect, useState } from "react";
import { api } from "./desktop";
import { periodName } from "./subscription";
type Window = {
  Observed?: number;
  Used: number;
  Reset: number;
  Minutes: number;
};
export type Sample = {
  At: number;
  Primary: Window | null;
  Secondary: Window | null;
};
const date = (t: number) => new Date(t * 1000).toLocaleString();
export function PlanQuota({ id }: { id: string }) {
  const [history, set] = useState<Sample[]>([]),
    [error, fail] = useState(false),
    [busy, wait] = useState(false);
  useEffect(() => {
    let live = true;
    const load = () =>
      api()
        .PlanQuota(id, false)
        .then((v) => {
          if (live) {
            set(v || []);
            fail(false);
          }
        })
        .catch(() => {
          if (live) fail(true);
        });
    load();
    const timer = setInterval(load, 60000);
    return () => {
      clearInterval(timer);
      live = false;
    };
  }, [id]);
  const latest = history.at(-1);
  return (
    <div className="quotaHistory">
      <div className="row">
        <small className="grow">
          {latest ? "额度快照 · " + date(latest.At) : "上游尚未上报额度"}
          {error && " · 查询失败"}
        </small>
        <button
          disabled={busy}
          onClick={async () => {
            wait(true);
            try {
              set((await api().PlanQuota(id, true)) || []);
              fail(false);
            } catch {
              fail(true);
            } finally {
              wait(false);
            }
          }}
        >
          {busy ? "查询中…" : "刷新额度"}
        </button>
      </div>
      {latest &&
        (["Primary", "Secondary"] as const).map((k) => {
          const w = latest[k];
          if (!w) return null;
          const values = history
            .flatMap((v, i) => {
              const point = v[k];
              if (
                !point ||
                point.Minutes !== w.Minutes ||
                (point.Observed &&
                  point.Observed === history[i - 1]?.[k]?.Observed)
              )
                return [];
              return [point.Used];
            })
            .slice(-60);
          return (
            <div key={k} className="row">
              <b>
                {periodName(w.Minutes, k === "Primary" ? "主窗口" : "次窗口")}
              </b>
              <progress value={w.Used} max={100} />
              <span>
                已用 {w.Used}% · 剩余 {Number((100 - w.Used).toFixed(2))}%
              </span>
              <small>
                {w.Observed && w.Observed !== latest.At
                  ? date(w.Observed) + " 上报 · "
                  : ""}
                {w.Reset > 0
                  ? w.Reset * 1000 <= Date.now()
                    ? "快照已过期"
                    : date(w.Reset) + " 重置"
                  : "重置时间未知"}
              </small>
              {values.length > 1 && (
                <svg
                  width="120"
                  height="28"
                  role="img"
                  aria-label="历史已用比例"
                >
                  <title>最近 {values.length} 次上报 · 按采样顺序</title>
                  <polyline
                    fill="none"
                    stroke="currentColor"
                    strokeWidth="2"
                    points={values
                      .map(
                        (v, i) =>
                          (i * 118) / (values.length - 1) +
                          "," +
                          (26 - v * 0.24),
                      )
                      .join(" ")}
                  />
                </svg>
              )}
            </div>
          );
        })}
    </div>
  );
}
