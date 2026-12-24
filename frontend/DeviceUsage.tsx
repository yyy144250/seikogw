import { useEffect, useState } from "react";
import { api } from "./desktop";
import { UsageTable, type Report } from "./OfflineUsage";

export type DeviceReport = {
  Report: Report;
  Sources: Record<string, { Updated: number; Problem: string; Exit: string }>;
};

export function DeviceUsage({ names }: { names: Record<string, string> }) {
  const [day, date] = useState(() => new Date().toISOString().slice(0, 10));
  const [revision, refresh] = useState(0);
  const [busy, setBusy] = useState(false);
  const [data, show] = useState<DeviceReport>();
  const [error, warn] = useState("");
  const [filter, select] = useState("");
  useEffect(() => {
    if (!day) return;
    let live = true;
    let timer: number;
    let syncing = false;
    async function read() {
      if (syncing) return;
      syncing = true;
      clearTimeout(timer);
      setBusy(true);
      try {
        const next = await api().SyncUsage(day);
        if (live) {
          show(next);
          warn("");
        }
      } catch (e) {
        if (live) warn(String(e));
      } finally {
        syncing = false;
        if (live) {
          setBusy(false);
          timer = window.setTimeout(read, 60000);
        }
      }
    }
    read();
    window.addEventListener("online", read);
    return () => {
      window.removeEventListener("online", read);
      live = false;
      clearTimeout(timer);
    };
  }, [day, revision]);
  const rows = Object.entries(data?.Sources || {});
  const labels: Record<string, string> = {};
  for (const [id, s] of rows)
    if (s.Exit && names[id]) labels[s.Exit] = names[id];
  const current = rows.filter(([, s]) => !s.Problem).length;
  const [origin, byOrigin] = useState(false);
  const exits = (origin ? data?.Report.Origins : data?.Report.Exits) || {};
  return (
    <article className="runPanel">
      <div className="row">
        <h2 className="grow">跨设备用量</h2>
        <label>
          日期（UTC）
          <input
            type="date"
            value={day}
            disabled={busy}
            onChange={(e) => {
              date(e.target.value);
              show(undefined);
              select("");
              warn("");
            }}
          />
        </label>
        <button disabled={busy || !day} onClick={() => refresh((x) => x + 1)}>
          {busy ? "同步中…" : "立即同步"}
        </button>
      </div>
      <small>
        本页每分钟读取所选日期的摘要。相同出口只计一次。后台按 UTC 补齐最近 7
        天，每条连接最多缓存 8 天。勾选「记住连接」可在重启后查看离线摘要，移除连接会清除缓存。
      </small>
      {error && <span role="alert">同步失败，当前结果可能已过期。{error}</span>}
      {data && (
        <>
          <div className="row">
            <strong className="grow">
              本次成功读取 {current} / {rows.length} 条连接
            </strong>
            <select
              aria-label="统计维度"
              value={origin ? "origin" : "exit"}
              onChange={(e) => {
                byOrigin(e.target.value === "origin");
                select("");
              }}
            >
              <option value="exit">按出口设备</option>
              <option value="origin">按发起设备</option>
            </select>
            <select
              aria-label="筛选设备"
              value={filter in exits ? filter : ""}
              onChange={(e) => select(e.target.value)}
            >
              <option value="">全部设备</option>
              {Object.keys(exits).map((id) => (
                <option key={id} value={id}>
                  {id === data.Report.Local ? "本机 · " : ""}
                  {labels[id] || id.slice(0, 8)}
                </option>
              ))}
            </select>
          </div>
          {rows.map(([id, s]) => (
            <div key={id} className="row runNumbers">
              <span className="grow">
                {names[id] && names[id] + " · "}授权 {id.slice(0, 8)}
                {s.Exit && " · 出口 " + s.Exit.slice(0, 8)}
              </span>
              {s.Updated > 0 && (
                <span>{new Date(s.Updated).toLocaleString()}</span>
              )}
              <span className={s.Problem ? "runBlocked" : "runReady"}>
                {s.Problem
                  ? s.Problem + (s.Updated ? " · 已计入缓存" : " · 未计入")
                  : "已同步"}
              </span>
            </div>
          ))}
          <UsageTable
            origin={origin}
            labels={labels}
            report={{ ...data.Report, Exits: exits }}
            filter={filter}
          />
        </>
      )}
    </article>
  );
}
