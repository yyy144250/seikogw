import { useEffect, useState } from "react";
import { api } from "./desktop";
import { usageBreakdown } from "./deviceCenter";
import { UsageTable, type Report } from "./OfflineUsage";

export type DeviceReport = {
  LocalName: string;
  Report: Report;
  Sources: Record<
    string,
    { Name: string; Updated: number; Problem: string; Exit: string }
  >;
};

export function DeviceUsage({
  names = {},
  localName,
}: {
  names?: Record<string, string>;
  localName?: string;
}) {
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
    if (s.Exit && (names[id] || s.Name)) labels[s.Exit] = names[id] || s.Name;
  if (data && (localName || data.LocalName))
    labels[data.Report.Local] = localName || data.LocalName;
  const breakdown = data && usageBreakdown(data.Report);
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
        天，每条连接最多缓存 8
        天。勾选「记住连接」可在重启后查看离线摘要，移除连接会清除缓存。
      </small>
      {error && <span role="alert">同步失败，当前结果可能已过期。{error}</span>}
      {data && (
        <>
          {!rows.length && (
            <small>
              当前只统计本机。到「设备共享」添加只读用量连接即可汇总其他电脑。
            </small>
          )}
          <div className="row runNumbers" style={{ flexWrap: "wrap", gap: 12 }}>
            <strong>
              已汇总 · {data.Report.Total.Requests.toLocaleString()} 次请求
            </strong>
            {breakdown && (
              <>
                <span>本机出口 · {breakdown.local.toLocaleString()} 次</span>
                <span>
                  远端出口 ·{" "}
                  {breakdown.remote === undefined
                    ? "暂无摘要"
                    : breakdown.remote.toLocaleString() + " 次"}
                </span>
              </>
            )}
            <span>用量已报告 {data.Report.Total.Known} 次</span>
            <span>
              未计价 {data.Report.Total.Requests - data.Report.Total.Priced} 次
            </span>
            {rows.length > current && (
              <span className="runBlocked">
                有离线或过期数据，请核对下方时间
              </span>
            )}
          </div>
          <small>
            发起设备指使用模型的电脑，出口设备指连接供应商的电脑。同一笔调用可分别查看，两种总计无需相加。
          </small>
          <div className="row" style={{ flexWrap: "wrap", gap: 10 }}>
            <strong className="grow">
              {rows.length
                ? "已同步 " + current + " / " + rows.length + " 条连接"
                : "仅本机"}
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
                {(names[id] || s.Name) && (names[id] || s.Name) + " · "}授权{" "}
                {id.slice(0, 8)}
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
