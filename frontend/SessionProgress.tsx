import { useState } from "react";
import { api } from "./desktop";
import { useReport } from "./Explore";
import { SessionSample } from "./SessionFindings";
import { SessionLink } from "./SessionLink";
import { purposeName } from "./purpose";
import { progressSummary, stepLabels } from "./progress";

export function SessionProgress({ id }: { id: string }) {
  const [version, refresh] = useState(0);
  const { data, notice } = useReport([id, version], async () => {
    const report = await api().SessionProgress(id, 0);
    return { report, summary: progressSummary(id, report) };
  });
  const r = data?.report;
  const a = r?.Activity;
  const steps = a?.Steps ?? [];
  return (
    <section className="diagnosticCard" aria-label="原会话进展">
      <div className="row">
        <b className="grow">原会话进展</b>
        {r?.Session && (
          <SessionLink
            id={id}
            snapshot={r.Snapshot}
            label="查看会话与工具交接"
          />
        )}
        <button className="bare" onClick={() => refresh((v) => v + 1)}>
          刷新进展
        </button>
      </div>
      {notice}
      {data && <span role="status">{data.summary}</span>}
      {r?.Session && a && (
        <>
          <small>
            普通 {a.Ordinary} · 辅助 {a.Auxiliary} · 用途未知 {a.Unknown} ·
            排除重叠 {a.Overlapping}
          </small>
          {steps.length > 0 && (
            <details className="sessionFindings">
              <summary>查看后续请求 · 选取 {steps.length} 条</summary>
              <small>
                按发起时间排列。仅看本机记录，无法确认自动重试、原线路恢复或任务完成。
              </small>
              {steps.map((s) => (
                <div className="row" key={s.ID}>
                  <span className="grow">
                    {purposeName(s.Purpose)} · {stepLabels[s.State]}{" "}
                    {s.Status || ""}
                    <small>{new Date(s.At).toLocaleString()}</small>
                  </span>
                  <SessionSample
                    secondary
                    id={s.ID}
                    session={r.Session}
                    snapshot={r.Snapshot}
                  />
                </div>
              ))}
            </details>
          )}
        </>
      )}
    </section>
  );
}
