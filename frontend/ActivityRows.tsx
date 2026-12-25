import {purposeName} from "./purpose";
import { isDemo } from "./remoteTask";
import type { Call } from "./history";
import { measures, clientName, fmt, outcome, type Activity } from "./activity";
import { ChevronRight } from "lucide-react";
export function Metrics({ page }: { page: Activity }) {
  return (
    <>
      <div className="activityMetrics">
        {measures(page).map(([name, value, note]) => (
          <div key={name}>
            <small>{name}</small>
            <b>{value}</b>
            <small>{note}</small>
          </div>
        ))}
      </div>
      {!!page.Count && (
        <small>
          共 {page.Count} 条，含取消 {page.Canceled} 条、未确认{" "}
          {page.Unconfirmed} 条。流式成功需有结束证据，旧记录沿用原口径。
        </small>
      )}
      {!!page.Relayed && (
        <small>含 {page.Relayed} 条纯中转，其用量在出口计入。</small>
      )}
    </>
  );
}
export function ActivityRows({
  rows,
  sessions,
  open,
}: {
  rows: Call[];
  sessions?: boolean;
  open: (c: Call) => void;
}) {
  return (
    <div className="activityList">
      {!!rows.length && (
        <div className="activityColumns" aria-hidden="true">
          <span>时间</span>
          <span>来源</span>
          <span>模型 / 耗时</span>
          <span>Token</span>
          <span>结果 / HTTP</span>
        </div>
      )}
      {rows.map((r) => (
        <button key={r.ID} onClick={() => open(r)}>
          <time title={new Date(r.At).toLocaleString()}>
            {new Date(r.At).toLocaleTimeString("zh-CN", { hour12: false })}
            <small>
              {new Date(r.At).toLocaleDateString("zh-CN", {
                month: "numeric",
                day: "numeric",
              })}
            </small>
          </time>
          <span className="callSource">
            <b>
              {isDemo(r.Model)
                ? "模拟自检"
                : r.Path === "local"
                  ? "本地 Codex"
                  : clientName(r.Client)}
            </b>
            <small>
              {sessions
                ? r.Session
                  ? "会话 " + r.Session.slice(0, 8)
                  : "会话未知"
                : r.Task?.Name || r.Project || purposeName(r.Purpose)}
            </small>
          </span>
          <span className="callTarget" title={r.Upstream || r.Model}>
            {r.Upstream || r.Model}
            <small>
              {r.Path === "local"
                ? "本地快照"
                : r.Attempts +
                  " 次尝试 · " +
                  (r.DurationMS > 0 && r.DurationMS < 1
                    ? "<1"
                    : Math.round(r.DurationMS)) +
                  " ms"}
            </small>
          </span>
          <span className="callTokens">
            {r.Known ? fmt(r.Input + r.Output) + " tok" : "用量未知"}
          </span>
          <span
            className="callOutcome"
            data-tone={
              r.Outcome === "failure" || outcome(r) === "失败"
                ? "bad"
                : outcome(r) === "成功"
                  ? "ok"
                  : ""
            }
          >
            {r.Path === "local" ? "快照" : outcome(r) + " " + (r.Status || "")}
          </span>
          <ChevronRight />
        </button>
      ))}
    </div>
  );
}
