import { Variants } from "./Variants";
import { Drivers } from "./Drivers";
import { ProjectHealth } from "./ProjectHealthPanel";
import { ProjectWeeklyPanel } from "./ProjectWeeklyPanel";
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
import { fmt, type Query } from "./activity";
import { api } from "./desktop";
import "./styles/portfolio.css";
import { money, tokens, ratio, when } from "./usageFacts";
export * from "./usageFacts";
import { Trend, Rankings } from "./UsageCharts";
export { Trend, Rankings };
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
  const [tab, showTab] = useView("projectTab", "健康分析");
  const [project, pick] = useView("project", "");
  const [dim, split] = useView<keyof typeof dims>("dimension", "Target");
  const [drill, open] = useState<Query>();
  const query = { ...q, Project: project };
  const overview = tab === "总览";
  const valid = tab !== "健康分析" && tab !== "项目周报" && q.Until > q.From;
  const menu = useReport(
    [stamp],
    () => api().ProjectOptions(),
    valid && !overview,
  );
  const { data, notice } = useReport(
    [query, stamp],
    () => api().Portfolio(query),
    valid && overview,
  );
  const options = overview ? data?.Projects : menu.data;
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
      <div className="sources pageTabs">
        {["健康分析", "项目周报", "总览", "费用变化", "配置对比"].map((t) => (
          <button key={t} onClick={() => showTab(t)} aria-pressed={t === tab}>
            {t}
          </button>
        ))}
      </div>
      {tab === "健康分析" ? (
        <ProjectHealth stamp={stamp} />
      ) : tab === "项目周报" ? (
        <ProjectWeeklyPanel stamp={stamp} />
      ) : (
        <>
          {toolbar}
          <div className="row">
            <select
              aria-label="项目"
              value={project}
              onChange={(e) => pick(e.target.value)}
            >
              <option value="">全部项目</option>
              {options?.map((s) => (
                <option key={s.Key} value={s.Key}>
                  {s.Label}
                </option>
              ))}
              {project && !options?.some((s) => s.Key === project) && (
                <option value={project}>
                  {project === "-" ? "未归属" : project}
                </option>
              )}
            </select>
            <small className="grow">本机出口 · 排除纯中转与连接自检</small>
            <button onClick={() => pick("-")}>未归属</button>
          </div>
          {overview ? notice : menu.notice}
        </>
      )}
      {tab === "配置对比" && valid && (
        <Variants query={query} names={names} stamp={stamp} />
      )}
      {tab === "费用变化" && valid && <Drivers query={query} stamp={stamp} />}
      {tab === "总览" && data && u && (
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
