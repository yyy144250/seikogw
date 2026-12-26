import { DailyContext } from "./ContextStrip";
import { DailyFocus } from "./CostFocus";
import { AgentEntry } from "./AgentEntry";
import { Brief } from "./Brief";
import { useState } from "react";
import { useReport } from "./Explore";
import { SessionLink } from "./SessionLink";
import { Panel } from "./Panel";
import { api } from "./desktop";
import { ActivityPanel } from "./ActivityPanel";
import { RequestDetail } from "./RequestDetail";
import { fmt, usd, type Query, type Activity } from "./activity";
import { purposeName } from "./purpose";
import { dayContext, dayGrowth, dayShare, dailyQuery, type DaySpend, type Cutoff } from "./daySpend";
import "./styles/daySpend.css";

export default function DailySpend({
  cutoff,
  close,
}: {
  cutoff: Cutoff;
  close: () => void;
}) {
  const { data, notice } = useReport(cutoff, async () => {
    const d = await api().DailySpend(cutoff.AsOf, cutoff.Snapshot);
    if (
      d.Day !== cutoff.Day ||
      d.Snapshot !== cutoff.Snapshot ||
      d.AsOf !== cutoff.AsOf
    )
      throw Error();
    return d;
  });
  return (
    <Panel title="今日消耗日报" close={close}>
      {notice}
      {data &&
        (data.Totals.Requests ? (
          <Report d={data} />
        ) : (
          <div className="row"><span className="grow">今天还没有本机出口请求。</span><AgentEntry /></div>
        ))}
    </Panel>
  );
}

function amounts(t: Activity["Totals"]) {
  return (
    (t.Known ? fmt(t.Input + t.Output) + " tok" : "计量未知") +
    " · " +
    (t.Priced ? usd(t.Cost) + " 估算" : "暂无计价")
  );
}

function Report({ d }: { d: DaySpend }) {
  const [sessions, setSessions] = useState(!!d.Sessions.Tokens?.length);
  const [cost, setCost] = useState(false);
  const [detail, show] = useState<{ title: string; query: Query }>();
  const [peak, open] = useState("");
  const ranks = sessions ? d.Sessions : d.Purposes;
  const rows = (cost ? ranks.Cost : ranks.Tokens) ?? [];
  const t = d.Totals;
  const failed = d.Categories?.find((s) => s.Kind === "failure");
  const aux = d.Categories?.find((s) => s.Kind === "auxiliary");
  const sample = useReport(
    peak,
    async () => {
      const p = await api().Activity(dailyQuery(d, { ID: peak }));
      if (p.Rows[0]?.ID !== peak || p.Snapshot !== d.Snapshot) throw Error();
      return p.Rows[0];
    },
    !!peak,
  );
  const name = (k: string) =>
    sessions ? d.Names[k] || "会话 " + k.slice(0, 8) : purposeName(k);
  const remainder = d.Unassigned;
  const example = cost ? remainder.CostID : remainder.PeakID;
  return (
    <div className="daySpend">
      <section className="diagnosticCard">
        <div className="row">
          <strong className="grow">{amounts(t)}</strong>
          <AgentEntry />
          <Brief
            source={{
              Kind: "daily",
              Snapshot: d.Snapshot,
              From: d.Day,
              Until: d.AsOf + 1,
            }}
          />
        </div>
        <small>
          本机出口 · {new Date(d.AsOf).toLocaleString()} · 共 {fmt(t.Requests)}{" "}
          次
        </small>
        <small>
          缺计量 {t.Requests - t.Known} 次 · 订阅 {t.Subscription} 次 ·
          非订阅已计价 {t.Priced} 次，未计价{" "}
          {t.Requests - t.Subscription - t.Priced} 次
        </small>
        {failed && (
          <div className="row">
            <span className="grow">
              失败或受限 {failed.Totals.Requests} 次 · {amounts(failed.Totals)}
              。先核对停止原因。
            </span>
            <button
              onClick={() =>
                show({
                  title: "今日出口请求",
                  query: dailyQuery(d, { Outcome: "failure" }),
                })
              }
            >
              查看失败
            </button>
          </div>
        )}
        {aux && (
          <div className="row">
            <span className="grow">
              其余请求中有 {aux.Totals.Requests} 次辅助调用 ·{" "}
              {amounts(aux.Totals)}。检查是否按预期触发。
            </span>
            {aux.PeakID && (
              <button onClick={() => open(aux.PeakID)}>
                查看辅助用量最高项
              </button>
            )}
          </div>
        )}
      </section>
      <DailyFocus report={d} />
      <div className="row">
        <b className="grow">最大来源</b>
        <div className="dayLinks">
          <select
            aria-label="日报分组"
            value={sessions ? "session" : "purpose"}
            onChange={(e) => setSessions(e.target.value === "session")}
          >
            <option value="session">按会话</option>
            <option value="purpose">按用途</option>
          </select>
          <select
            aria-label="日报排序"
            value={cost ? "cost" : "tokens"}
            onChange={(e) => setCost(e.target.value === "cost")}
          >
            <option value="tokens">按 Token</option>
            <option value="cost" disabled={!t.Priced}>
              按已计价费用
            </option>
          </select>
        </div>
      </div>
      <small>
        共 {ranks.Count} 组，最多显示前五组 ·{" "}
        {cost ? "占今日已计价小计，订阅不折算金额" : "占今日上报 Token，含订阅"}{" "}
        {sessions && (d.Contexts
          ? "· 入口 JSON 只统计今日上报 Token 前五会话的当天请求。整段时间线沿用本次快照，可能跨天。"
          : "· 完整会话可能跨天")}
      </small>
      {!rows.length && (
        <small>此分组没有可排名记录，试试切换到请求用途。</small>
      )}
      {rows.map((g) => {
        const id = cost ? g.CostID : g.PeakID;
        const share = dayShare(g.Totals, t, cost);
        const title = name(g.Kind);
        const context = dayContext(d, sessions, g.Kind);
        const growth = dayGrowth(context);
        return (
          <div className="row daySource" key={g.Kind}>
            <div className="grow">
              <b>
                {title} {share && " · " + share}
              </b>
              <small>
                {amounts(g.Totals)} · 共 {fmt(g.Totals.Requests)} 次，计量{" "}
                {g.Totals.Known} 次，计价 {g.Totals.Priced} 次
              </small>
              <DailyContext profile={context} compact />
              {growth && <small className="dayGrowth">{growth}</small>}
            </div>
            <div className={growth ? "dayLinks withTimeline" : "dayLinks"}>
              <button onClick={() => open(id)}>
                {cost ? "费用最高" : "用量最高"}
              </button>
              <button
                onClick={() =>
                  show({
                    title,
                    query: dailyQuery(
                      d,
                      sessions ? { Session: g.Kind } : { Purpose: g.Kind },
                    ),
                  })
                }
              >
                今日明细
              </button>
              {sessions && (
                <SessionLink
                  id={id}
                  snapshot={d.Snapshot}
                  label="完整会话"
                />
              )}
              {growth && (
                <SessionLink
                  id={id}
                  snapshot={d.Snapshot}
                  label="查看整段时间线"
                  openGrowth
                />
              )}
            </div>
          </div>
        );
      })}
      {sessions && !!remainder.Totals.Requests && (
        <div className="row">
          <span className="grow">
            未归属会话 {remainder.Totals.Requests} 次 ·{" "}
            {amounts(remainder.Totals)}。已计入当天总量。
          </span>
          {example && (
            <button onClick={() => open(example)}>查看未归属样本</button>
          )}
        </div>
      )}
      <small>
        同一批请求可按会话或用途查看，两个维度不能相加。关闭后刷新概览可纳入新记录。
      </small>
      {detail && <ActivityPanel {...detail} close={() => show(undefined)} />}
      {peak && sample.notice}
      {sample.data && (
        <RequestDetail row={sample.data} close={() => open("")} />
      )}
    </div>
  );
}
