import { DailyContext } from "./ContextStrip";
import { useState } from "react";
import { Check, Copy, Target } from "lucide-react";
import { SessionSample } from "./SessionFindings";
import { SessionLink } from "./SessionLink";
import {
  copyOpportunity,
  opportunityText,
  type Suggestion,
} from "./costOpportunity";
import { ContextCoach } from "./ContextCoachPanel";
import { coachTips } from "./contextCoach";
import { jsonSize } from "./contextMetrics";
import { dailyCandidates, type DaySpend } from "./daySpend";
import "./styles/costFocus.css";

export function CostFocus({
  opportunity: o,
  daily = false,
  ...scope
}: {
  opportunity: Suggestion;
  daily?: boolean;
  session: string;
  snapshot: number;
}) {
  const [copy, setCopy] = useState<"idle" | "busy" | "done" | "failed">("idle");
  const { fact, detail, prompt } = opportunityText(o);
  const carry = o.Kind === "tool_carry";
  async function copyPrompt() {
    setCopy("busy");
    setCopy(
      await copyOpportunity(o, (text) => window.runtime.ClipboardSetText(text)),
    );
  }
  return (
    <div className="costFocus">
      <div>
        <b>{fact}</b>
        <small>{detail}</small>
      </div>
      <div className="row nextStep">
        <div className="grow">
          <b>下一步</b>
          <p>{prompt}</p>
        </div>
        <button disabled={copy === "busy"} onClick={copyPrompt}>
          {copy === "done" ? <Check /> : <Copy />}
          <span role="status">
            {copy === "busy"
              ? "复制中…"
              : copy === "done"
                ? "已复制提示"
                : copy === "failed"
                  ? "重试复制"
                  : "复制给 Agent"}
          </span>
        </button>
        {copy === "failed" && (
          <small role="alert">
            复制失败，也可以直接选中上面的提示手动复制。
          </small>
        )}
      </div>
      {o.Kind !== "recurring_part" && (
        <div className="row costSamples">
          <SessionSample {...scope} id={o.PreviousID}>
            {carry ? "首次携带" : "前一条请求"}
          </SessionSample>
          <SessionSample {...scope} id={o.ID}>
            {carry ? "最近携带" : "后一条请求"}
          </SessionSample>
          {daily && (
            <SessionLink
              id={o.ID}
              snapshot={scope.snapshot}
              label="查看完整会话"
            />
          )}
        </div>
      )}
    </div>
  );
}

export function DailyFocus({ report }: { report: DaySpend }) {
  const [key, select] = useState<string>();
  const rows = dailyCandidates(report, (profile) =>
    coachTips(profile, jsonSize, true),
  );
  const current = rows.find((r) => r.Session === key) ?? rows[0];
  const other = current?.opportunity;
  const showOther =
    other &&
    (other.Kind !== "tool_carry" ||
      !current.tips.some((t) => t.kind === "carry"));
  const name = (key: string) => {
    const label = report.Names[key] || "会话 " + key.slice(0, 8);
    const totals = report.Sessions.Tokens?.find((r) => r.Kind === key)?.Totals;
    return totals?.Known
      ? label + " · " + (totals.Input + totals.Output).toLocaleString() + " tok"
      : label;
  };
  return (
    <section aria-label="先优化哪段会话" className="dailyFocus">
      <div className="row">
        <b>
          <Target aria-hidden />
          先优化哪段会话
        </b>
        {rows.length > 1 ? (
          <select
            aria-label="切换优化建议对应的会话"
            value={current.Session}
            title={name(current.Session)}
            onChange={(e) => select(e.target.value)}
          >
            {rows.map((r, i) => (
              <option value={r.Session} key={r.Session}>
                {i + 1} / {rows.length} · {name(r.Session)}
              </option>
            ))}
          </select>
        ) : (
          current && <span className="grow">{name(current.Session)}</span>
        )}
      </div>
      {current ? (
        <>
          <small>
            从今日上报 Token 前 5
            的会话中，按用量列出有建议的会话。排序不代表能省多少费用。
          </small>
          <DailyContext profile={current.profile} />
          {current.profile && current.tips.length > 0 && (
            <ContextCoach
              key={current.Session + ":" + report.Snapshot}
              tips={current.tips}
              report={current.profile}
              session={current.Session}
              snapshot={report.Snapshot}
              dailyLink={
                <SessionLink
                  id={current.PeakID}
                  snapshot={report.Snapshot}
                  label="查看完整会话"
                />
              }
            />
          )}
          {showOther &&
            (current.tips.length ? (
              <details className="dailyOther" key={current.Session}>
                <summary>
                  还有一条建议 ·{" "}
                  {other.Kind === "cache_drop"
                    ? "缓存命中下降"
                    : other.Kind === "input_growth"
                      ? "输入增长"
                      : "重复携带"}
                </summary>
                <CostFocus
                  opportunity={other}
                  session={current.Session}
                  snapshot={report.Snapshot}
                />
              </details>
            ) : (
              <CostFocus
                key={current.Session}
                opportunity={other}
                session={current.Session}
                snapshot={report.Snapshot}
                daily
              />
            ))}
        </>
      ) : (
        <small>
          {report.Sessions.Tokens?.length
            ? "今天用量靠前的会话中，暂无足够证据给出建议。可在下方查看具体请求。"
            : "今天还没有可按上报 Token 排名的会话。可在下方按用途查看请求。"}
        </small>
      )}
    </section>
  );
}
