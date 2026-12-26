import { useState } from "react";
import { ChevronLeft } from "lucide-react";
import { api } from "./desktop";
import { useReport } from "./Explore";
import { Trend } from "./UsageCharts";
import { ProjectEvidence } from "./ProjectEvidence";
import { fmt, usd, type Query } from "./activity";
import { money, tokens, type Usage } from "./usageFacts";
import { purposeName } from "./purpose";
import {
  projectTitle,
  changeStory,
  groupQuery,
  healthQuery,
  signed,
  type Drivers,
  type Pulse,
  type Selection,
  type HealthReport,
  type HealthRow,
} from "./projectHealth";

type Inspect = (q: Query) => void;
export function ProjectHealthCase({
  row,
  report,
  back,
  backLabel = "返回项目列表",
  open,
}: {
  row: HealthRow;
  report: HealthReport;
  back: () => void;
  backLabel?: string;
  open: Inspect;
}) {
  const q: Selection = {
    Key: row.Key,
    Period: report.Period,
    Snapshot: report.Snapshot,
  };
  const { data, notice } = useReport([q], () => api().ProjectDrivers(q));
  const current = healthQuery(q, row.Key);
  const same =
    data &&
    (["Before", "After"] as const).every((k) => {
      const a = row[k],
        b = data.Summary[k];
      return (
        a.Requests === b.Requests &&
        a.Input === b.Input &&
        a.Output === b.Output &&
        a.Latest === b.Latest
      );
    });
  return (
    <div className="healthCase">
      <div className="row">
        <button className="bare healthBack" onClick={back}>
          <ChevronLeft />
          {backLabel}
        </button>
        <h2>{projectTitle(row)}</h2>
        <small>{row.Key}</small>
      </div>
      {notice}
      {data &&
        (same ? (
          <>
            <CaseSummary
              pulse={data.Summary}
              show={(side, filters) =>
                open({ ...healthQuery(q, row.Key, side), ...filters })
              }
            />
            <ProjectEvidence q={q} open={open} requests={row.After.Requests} />
            <article>
              <Trend
                series={data.Series}
                open={(bucket) =>
                  open({ ...current, From: bucket.From, Until: bucket.Until })
                }
              />
            </article>
            <Sources report={data} q={q} open={open} />
          </>
        ) : (
          <p role="alert">项目归属有变化，请刷新后再看明细。</p>
        ))}
    </div>
  );
}

function CaseSummary({
  pulse: p,
  show,
}: {
  pulse: Pulse;
  show: (which: "before" | "after", filters?: Query) => void;
}) {
  const { Before: a, After: b, Tokens: movement } = p;
  const unknown = b.Requests - b.Completed - b.FailedCalls - b.Canceled;
  const mean = (u: Usage) =>
    u.Known ? fmt(Math.round((u.Input + u.Output) / u.Known)) : "—";
  const cost = p.CostDelta;
  return (
    <article className="caseSummary">
      <h2>{changeStory(p)}</h2>
      <div className="caseMeasures">
        <div>
          <small>已上报 Token</small>
          <b>{tokens(b)}</b>
          <small>上期 {tokens(a)}</small>
        </div>
        <div>
          <small>本期请求</small>
          <b>{fmt(b.Requests)}</b>
          <small>上期 {fmt(a.Requests)} 次</small>
        </div>
        <div>
          <small>已计量单次平均</small>
          <b>{mean(b)}</b>
          <small>上期 {mean(a)}</small>
        </div>
        <div>
          <small>本期已计价</small>
          <b>{money(b)}</b>
          <small>
            {cost == null
              ? b.Priced + "/" + b.Requests + " 次计价 · 不比差额"
              : "变化 " +
                (cost < 0 ? "−" : cost > 0 ? "+" : "") +
                usd(Math.abs(cost))}
          </small>
        </div>
      </div>
      <details className="caseMath">
        <summary>
          {movement ? "怎么拆分变化" : "查看计量范围"} · 本期 {b.Known}/
          {b.Requests} 次有计量
        </summary>
        <p>
          上期 {a.Known}/{a.Requests} 次有计量，输入{" "}
          {a.Known ? fmt(a.Input) : "—"}、输出 {a.Known ? fmt(a.Output) : "—"}
          。本期输入 {b.Known ? fmt(b.Input) : "—"}、输出{" "}
          {b.Known ? fmt(b.Output) : "—"}。缓存已包含在输入里。
        </p>
        {movement && (
          <p>
            按上期每次平均用量计算，请求次数变化贡献 {signed(movement.Volume)}{" "}
            Token。剩下的 {signed(movement.PerRequest)} Token
            来自平均用量变化，工作内容也可能不同。
          </p>
        )}
        <p>
          本期 {b.Subscription} 次订阅调用，费用只统计有单价的用量。上期已计价{" "}
          {money(a)}。
        </p>
      </details>
      <div className="row caseChecks">
        <button disabled={!b.Requests} onClick={() => show("after")}>
          本期明细
        </button>
        <button
          className="bare"
          disabled={!a.Requests}
          onClick={() => show("before")}
        >
          上期明细
        </button>
        <span className="grow" />
        <button
          className="bare caseFailures"
          disabled={!b.FailedCalls}
          onClick={() => show("after", { Outcome: "failure" })}
        >
          失败 {b.FailedCalls}
        </button>
        <button
          className="bare"
          disabled={!unknown}
          onClick={() => show("after", { Outcome: "unknown" })}
        >
          未确认 {unknown}
        </button>
        <button
          className="bare"
          disabled={!b.Canceled}
          onClick={() => show("after", { Outcome: "canceled" })}
        >
          取消 {b.Canceled}
        </button>
      </div>
    </article>
  );
}
function Sources({
  q,
  report,
  open,
}: {
  q: Selection;
  report: Drivers;
  open: Inspect;
}) {
  const [mode, select] = useState<"Targets" | "Purposes">("Targets");
  const full = !!report.Summary.Tokens;
  return (
    <article className="projectSources">
      <div className="row">
        <h2 className="grow">用量来自哪里</h2>
        <div className="row segments" role="group" aria-label="用量拆分方式">
          <button
            aria-pressed={mode === "Targets"}
            onClick={() => select("Targets")}
          >
            按模型
          </button>
          <button
            aria-pressed={mode === "Purposes"}
            onClick={() => select("Purposes")}
          >
            按用途
          </button>
        </div>
      </div>
      <small>
        {full ? "按 Token 增减幅度" : "按本期已上报 Token"}列出前 8 项 ·
        点击用量查看请求
      </small>
      <div className="sourceLine">
        <span>{mode === "Targets" ? "出站模型" : "请求用途"}</span>
        <span>上期 Token</span>
        <span>本期 Token</span>
        <span>差额</span>
      </div>
      {report[mode].map((g) => (
        <div className="sourceLine" key={g.Key}>
          <b>{mode === "Targets" ? g.Key || "目标未知" : purposeName(g.Key)}</b>
          {(["before", "after"] as const).map((side) => {
            const u = side === "before" ? g.Before : g.After;
            return (
              <button
                key={side}
                className="bare"
                disabled={!u.Requests || !g.Key}
                onClick={() => open(groupQuery(q, mode, g, side))}
              >
                {!u.Requests
                  ? "无记录"
                  : !u.Known
                    ? "未计量"
                    : tokens(u) + (u.Known < u.Requests ? "（部分）" : "")}
              </button>
            );
          })}
          <span>{g.Contribution == null ? "—" : signed(g.Contribution)}</span>
        </div>
      ))}
    </article>
  );
}
