import { useState } from "react";
import { ActivityPanel } from "./ActivityPanel";
import {
  useView,
  useRange,
  useReport,
  Sample,
  Figures,
  type Range,
} from "./Explore";
import { clientName, usd, fmt, type Query, type Activity } from "./activity";
import { api } from "./desktop";
import "./styles/portfolio.css";
export type Usage = Activity["Totals"] & {
  Reasoning: number;
  ReasoningKnown: number;
  Issues: number;
  Completed: number;
  Truncated: number;
  Canceled: number;
  FailedCalls: number;
  Limited: number;
  Fallbacks: number;
  Retries: number;
  Last: number;
  Latest: string;
};
export type Slice = Usage & Range & { Key: string; Label: string };
type Highlight = {
  ID: string;
  Model: string;
  At: number;
  Note: string;
  Tokens: number;
  Known: boolean;
};
export type Portfolio = {
  Summary: Usage;
  Sessions: number;
  Tasks: number;
  Projects: Slice[];
  Series: Slice[];
  Ranks: Record<string, Slice[]>;
  Biggest: Highlight[] | null;
  Problems: Highlight[] | null;
};
export const money = (v: Usage) => (v.Priced ? usd(v.Cost) : "—");
export const tokens = (v: Usage) => (v.Known ? fmt(v.Input + v.Output) : "—");
export const ratio = (a: number, b: number) =>
  b ? ((100 * a) / b).toFixed(1) + "%" : "—";
export const short = (v: number) =>
  Intl.NumberFormat("en", {
    notation: "compact",
    maximumFractionDigits: 1,
  }).format(v);
export const when = (at: number) =>
  new Date(at).toLocaleString("zh-CN", {
    month: "numeric",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
const measures = ["Token", "费用", "请求", "异常"];
function amount(m: string, r: Usage) {
  return m === "Token"
    ? r.Input + r.Output
    : m === "费用"
      ? r.Cost
      : m === "请求"
        ? r.Requests
        : r.Issues;
}
export function Trend({
  series,
  open,
}: {
  series: Slice[];
  open: (s: Slice) => void;
}) {
  const [m, pick] = useState("Token");
  const [active, hover] = useState<Slice>();
  const peak = Math.max(...series.map((r) => amount(m, r)));
  const label = (s: Slice) =>
    m === "费用" ? money(s) : m === "Token" ? tokens(s) : fmt(amount(m, s));
  return (
    <div className="trend">
      <div className="row">
        <h2 className="grow">使用趋势</h2>
        <div className="sources">
          {measures.map((key) => (
            <button
              key={key}
              aria-pressed={key === m}
              onClick={() => pick(key)}
            >
              {key}
            </button>
          ))}
        </div>
      </div>
      <small>
        {active && series.includes(active)
          ? when(active.From) +
            " – " +
            when(active.Until) +
            " · " +
            label(active) +
            " · " +
            active.Requests +
            " 次请求"
          : "点击时间段查看对应请求 · 空缺表示无记录或未上报"}
      </small>
      <div className="plot">
        <div className="axis">
          <span>{m === "费用" ? usd(peak) : short(peak)}</span>
          <span>0</span>
        </div>
        <div className="columns" onMouseLeave={() => hover(undefined)}>
          {series.map((s) => (
            <button
              key={s.From}
              aria-label={when(s.From) + " · " + label(s)}
              title={when(s.From) + " · " + label(s)}
              disabled={!s.Requests}
              onClick={() => open(s)}
              onMouseEnter={() => hover(s)}
              onFocus={() => hover(s)}
              onBlur={() => hover(undefined)}
            >
              <i
                style={{
                  height: (peak ? (amount(m, s) * 100) / peak : 0) + "%",
                }}
              />
            </button>
          ))}
        </div>
      </div>
      <div className="axisDates">
        {series
          .filter(
            (s, i) =>
              i === 0 ||
              i === series.length - 1 ||
              (series.length > 4 && i === Math.floor(series.length / 2)),
          )
          .map((s) => (
            <small key={s.From}>{when(s.From)}</small>
          ))}
      </div>
    </div>
  );
}
export function Rankings({
  items,
  open,
  dim,
  total,
  names,
}: {
  items: Slice[];
  open: (s: Slice) => void;
  dim: string;
  total: number;
  names?: Map<number, string>;
}) {
  const [expanded, toggle] = useState(false);
  const label = (s: Slice) =>
    dim === "Client"
      ? clientName(s.Key)
      : dim === "Line"
        ? s.Label.replace(
            /^-?\d+/,
            (x) => names?.get(+x) || (+x === -2 ? "订阅" : "供应商 #" + x),
          )
        : s.Label || "未知";
  return (
    <div>
      {items.slice(0, expanded ? items.length : 5).map((s) => (
        <button key={s.Key} className="rankRow" onClick={() => open(s)}>
          <div>
            <b>{label(s)}</b>
            <small>
              {fmt(s.Requests)} 次 · {money(s)} · 异常 {s.Issues}
            </small>
            <i
              style={{
                width: total ? (100 * (s.Input + s.Output)) / total + "%" : "0",
              }}
            />
          </div>
          <div>
            <b>{tokens(s)}</b>
            <small>
              {s.Known ? ratio(s.Input + s.Output, total) : "未计量"}
            </small>
          </div>
        </button>
      ))}
      {!items.length && <p>暂无可归属记录</p>}
      {items.length > 5 && (
        <button className="bare" onClick={() => toggle(!expanded)}>
          {expanded ? "收起" : "展开 " + items.length + " 项"}
        </button>
      )}
    </div>
  );
}
const dims = {
  Target: "模型",
  Client: "客户端",
  Line: "账号线路",
  Session: "会话",
  Task: "任务",
  Launcher: "启动器",
};
export function Projects({ names }: { names: Map<number, string> }) {
  const { q, stamp, toolbar } = useRange("portfolio");
  const [project, pick] = useView("project", "");
  const [dim, split] = useView<keyof typeof dims>("dimension", "Target");
  const [drill, open] = useState<Query>();
  const query = { ...q, Project: project };
  const { data, notice } = useReport(
    [query, stamp],
    () => api().Portfolio(query),
    q.Until > q.From,
  );
  const u = data?.Summary;
  const view = (params: Query) =>
    open({
      ...q,
      Outlet: true,
      ...(project === "-" ? { Unassigned: true } : { ProjectID: project }),
      ...params,
    });
  return (
    <div className="explore">
      {toolbar}
      <div className="row">
        <select
          aria-label="项目"
          value={project}
          onChange={(e) => pick(e.target.value)}
        >
          <option value="">全部项目</option>
          {data?.Projects.map((s) => (
            <option key={s.Key} value={s.Key}>
              {s.Label}
            </option>
          ))}
          {project && !data?.Projects.some((s) => s.Key === project) && (
            <option value={project}>
              {project === "-" ? "未归属" : project}
            </option>
          )}
        </select>
        <small className="grow">本机出口 · 排除纯中转与连接自检</small>
        <button onClick={() => pick("-")}>未归属</button>
      </div>
      {notice}
      {data && u && (
        <>
          {(!u.Requests ||
            project === "-" ||
            data.Projects.every((x) => x.Key === "-")) && (
            <article>
              <h2>
                {u.Requests ? "这些请求没有可靠的项目身份" : "暂无匹配的请求"}
              </h2>
              <p>
                在任务复盘关联项目，或从客户端接入打开项目专属终端。共享入口和仅有旧名称的记录保留在未归属中。
              </p>
            </article>
          )}
          {!!u.Requests && (
            <>
              <article>
                <Figures
                  items={[
                    [
                      "已上报 Token",
                      tokens(u),
                      u.Known + " / " + u.Requests + " 次有计量",
                    ],
                    [
                      "已计价费用",
                      money(u),
                      u.Priced + " 次计价 · 订阅 " + u.Subscription,
                    ],
                    [
                      "请求",
                      fmt(u.Requests),
                      data.Sessions + " 个会话 · " + data.Tasks + " 项任务",
                    ],
                    [
                      "异常与提示",
                      fmt(u.Issues),
                      "未计量 " + ratio(u.Requests - u.Known, u.Requests),
                    ],
                  ]}
                />
                <div className="ledger">
                  <span>
                    输入 {u.Known ? fmt(u.Input) : "—"} · 含缓存{" "}
                    {u.ReadReported ? fmt(u.Cached) : "—"}
                  </span>
                  <span>
                    输出 {u.Known ? fmt(u.Output) : "—"} · 含推理{" "}
                    {u.ReasoningKnown ? fmt(u.Reasoning) : "—"}
                  </span>
                  <button className="bare" onClick={() => view({})}>
                    最近 {when(u.Last)} · 明细 ›
                  </button>
                </div>
              </article>
              <article>
                <Trend
                  series={data.Series}
                  open={(s) => view({ From: s.From, Until: s.Until })}
                />
              </article>
              <div className="splitGrid">
                <article>
                  <h2>项目排行</h2>
                  <small>占全部已报告 Token · 点击筛选项目</small>
                  <Rankings
                    dim="Project"
                    items={data.Projects}
                    total={data.Projects.reduce(
                      (a, s) => a + s.Input + s.Output,
                      0,
                    )}
                    open={(s) => pick(s.Key)}
                  />
                </article>
                <article>
                  <div className="row">
                    <h2 className="grow">使用分布</h2>
                    <select
                      aria-label="分布"
                      value={dim}
                      onChange={(e) =>
                        split(e.target.value as keyof typeof dims)
                      }
                    >
                      {Object.entries(dims).map(([k, n]) => (
                        <option key={k} value={k}>
                          {n}
                        </option>
                      ))}
                    </select>
                  </div>
                  <small>当前范围 · 按 Token 排名前 50 · 点击查明细</small>
                  <Rankings
                    names={names}
                    items={data.Ranks[dim] || []}
                    dim={dim}
                    total={u.Input + u.Output}
                    open={(s) =>
                      view(
                        dim === "Client" && !s.Key
                          ? { Shared: true }
                          : { [dim]: s.Key },
                      )
                    }
                  />
                </article>
              </div>
              <div className="splitGrid">
                {[data.Biggest, data.Problems].map((list, i) => (
                  <article key={i}>
                    <h2>{i ? "最近异常与提示" : "高消耗请求"}</h2>
                    <div className="evidenceList">
                      {list?.map((h) => (
                        <Sample key={h.ID} id={h.ID}>
                          {h.Model} · {i ? h.Note : fmt(h.Tokens) + " Token"}
                          <small>{when(h.At)}</small>
                        </Sample>
                      ))}
                      {!list?.length && <small>无匹配记录</small>}
                    </div>
                  </article>
                ))}
              </div>
            </>
          )}
        </>
      )}
      {drill && (
        <ActivityPanel
          query={drill}
          title="项目请求明细"
          close={() => open(undefined)}
        />
      )}
    </div>
  );
}
