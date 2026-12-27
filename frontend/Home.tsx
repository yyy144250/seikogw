import type { Cutoff } from "./daySpend";
import { CostWatches } from "./CostWatches";
import { WeeklyReminder } from "./WeeklyReminder";
import { InFlight } from "./InFlight";
import { lazy, Suspense, useState, useEffect, type ReactNode } from "react";
import {
  ArrowUpRight,
  ArrowRight,
  Plus,
  Monitor,
  MonitorCheck,
  RefreshCw,
  Network,
  Layers,
  GitCompareArrows,
  ListChecks,
  FolderKanban,
  Radio,
  ChevronRight,
  AlertCircle,
} from "lucide-react";
import { api } from "./desktop";
import { sharingSummary } from "./deviceCenter";
import type { DesktopUI } from "./useDesktop";
import { Page } from "./navigation";
import { clientName, fmt, usd, type Query } from "./activity";
import { ActivityRows } from "./ActivityRows";
import { ActivityPanel, TaskReview } from "./ActivityPanel";
import { taskNotice } from "./runBudget";
import { quotaHint } from "./subscription";
import { RequestDetail } from "./RequestDetail";
import type { Call } from "./history";
import { LauncherStatus } from "./LauncherStatus";
import { launchLabel } from "./launchLabel";
import { Disclosure } from "./Disclosure";
import { Sample, selectView, useView } from "./Explore";
import { Trend, Rankings } from "./UsageCharts";
import { money, tokens, when, type Slice } from "./usageFacts";
import { GettingStarted } from "./GettingStarted";
import { type HomeReport, difference, issueNote } from "./homeFacts";
import "./styles/activity.css";
import "./styles/home.css";

import { useProjectUpdates } from "./Explore";

const DailySpend = lazy(() => import("./DailySpend"));

function useHome() {
  const [data, set] = useState<HomeReport>();
  const [error, fail] = useState(false);
  const [refresh, reload] = useState(0);
  useProjectUpdates(() => reload((v) => v + 1));
  const [devices, describe] = useState("读取中…");
  const [busy, wait] = useState(false);
  useEffect(() => {
    let live = true,
      timer = 0,
      last: HomeReport | undefined;
    async function read() {
      timer = 0;
      if (!last || !document.hidden) {
        if (!last) wait(true);
        try {
          const next = await api().HomeActivity(
            last?.Snapshot ?? 0,
            last?.Day ?? 0,
          );
          if (!live) return;
          if (next) set((last = next));
          fail(false);
        } catch {
          if (live) fail(true);
        } finally {
          if (live) wait(false);
        }
        // Only read local sharing state. A pairing alone says nothing about
        // current reachability. Live peer checks are on the Devices page.
        if (live) {
          try {
            const d = await api().Devices();
            if (live) describe(sharingSummary(d, Date.now()));
          } catch {
            if (live) describe("共享状态未知");
          }
        }
      }
      if (live) timer = window.setTimeout(read, 20000);
    }
    function resume() {
      if (!document.hidden && timer) {
        clearTimeout(timer);
        void read();
      }
    }
    document.addEventListener("visibilitychange", resume);
    void read();
    return () => {
      document.removeEventListener("visibilitychange", resume);
      live = false;
      clearTimeout(timer);
    };
  }, [refresh]);
  return {
    data,
    error,
    devices,
    busy,
    refresh,
    reload: () => reload((v) => v + 1),
  };
}

function Tile({
  label,
  value,
  note,
  delta,
  open,
  warn = false,
}: {
  label: string;
  value: ReactNode;
  note: string;
  delta?: string;
  open: () => void;
  warn?: boolean;
}) {
  return (
    <button className="homeTile" data-warn={warn} onClick={open}>
      <span>
        {label}
        <ArrowUpRight />
      </span>
      <b>{value}</b>
      <small>{note}</small>
      {delta && <small>{delta}</small>}
    </button>
  );
}

function Connections({ ui }: { ui: DesktopUI }) {
  if (!ui.state) return null;
  const { state, nav, run } = ui;
  const clients = Object.entries(state.Clients ?? {});
  const project = state.LatestProject;
  const managed = state.Managed ?? [];
  if (!clients.length && !managed.length && !project) return null;
  return (
    <Disclosure
      title="接入与启动"
      icon={MonitorCheck}
      meta={clients.length + " 个启动器"}
    >
      <div className="homeLaunchers">
        {project && (
          <div>
            <b>最近项目 · {project.Project}</b>
            <LauncherStatus entry={project.Entry} ui={ui} />
          </div>
        )}
        {clients.map(([id, entry]) => {
          const reason = entry.Paused
            ? "账号已暂停"
            : !entry.Account && !state.Active
              ? "请先启动网关并启用线路"
              : ui.busy
                ? "正在处理上一项操作"
                : "";
          return (
            <div key={id}>
              <div className="row">
                <b>{clientName(id)}</b>
                <span className="grow">{entry.Model}</span>
                {reason ? (
                  <small>{reason}</small>
                ) : (
                  <button onClick={() => run(() => api().OpenClient(id))}>
                    选择项目启动
                  </button>
                )}
              </div>
              <LauncherStatus entry={entry} ui={ui} />
            </div>
          );
        })}
        {!!managed.length && (
          <button onClick={() => nav(Page.clients)}>
            已配置 · {managed.map(clientName).join("、")} · 管理接入
          </button>
        )}
      </div>
    </Disclosure>
  );
}

function Alerts({ ui }: { ui: DesktopUI }) {
  const disabled = ui.rows.filter(
    (p) => p.Enabled && p.Keys?.length && !p.Keys.some((k) => k.Enabled),
  );
  const failed = Object.values(ui.sourceStatus).filter(
    (x) => x.state === "failed",
  ).length;
  const quota = ui.subscription && quotaHint(ui.subscription, Date.now());
  const tasks = ui.state?.Runs?.filter(taskNotice) ?? [];
  const notices: [string, number][] = [];
  if (ui.running && ui.state?.Route !== -3 && !ui.state?.Active)
    notices.push(["转发已暂停，检查可用上游", Page.gateway]);
  if (failed)
    notices.push([failed + " 个来源同步失败，查看模型库", Page.models]);
  if (disabled.length)
    notices.push([
      disabled.map((p) => p.Name).join("、") + " 的账号均已停用",
      Page.providers,
    ]);
  if (quota?.includes("额度紧张")) notices.push([quota, Page.accounts]);
  if (tasks.length)
    notices.push([
      tasks[0].Task.Name +
        " · " +
        taskNotice(tasks[0]) +
        "（共 " +
        tasks.length +
        " 项任务待处理）",
      Page.tasks,
    ]);
  return notices.length ? (
    <div className="attention">
      {notices.map(([title, page]) => (
        <button key={page} onClick={() => ui.nav(page)}>
          <AlertCircle />
          <span className="grow">{title}</span>
          <ChevronRight />
        </button>
      ))}
    </div>
  ) : null;
}

export function Home({ ui }: { ui: DesktopUI }) {
  const { data, error, devices, busy, refresh, reload } = useHome();
  const { state, nav, running, rows } = ui;
  const [dim, choose] = useView<"Project" | "Target" | "Client">(
    "homeRank",
    "Project",
  );
  const [drill, show] = useState<{ title: string; query: Query }>();
  const [selected, open] = useState<Call>();
  const [report, daily] = useState<Cutoff>();
  const [trends, showTrends] = useView("homeTrends", false);
  const [expanded, expand] = useView("homeExpanded", false);
  const [compare, setCompare] = useState(false);
  if (!state || !data)
    return (
      <article className="overviewPending" role="status">
        {error || ui.error ? (
          <>
            <AlertCircle />
            <span>无法读取本机概览</span>
            <button
              onClick={() => {
                reload();
                void ui.run(ui.sync);
              }}
            >
              重新读取
            </button>
          </>
        ) : (
          "正在读取本机概览…"
        )}
      </article>
    );
  const { Today: t, Previous: b, Launches: pair } = data;
  const a = t.Summary;
  const delta = (metric: Parameters<typeof difference>[2]) =>
    compare && b.Requests
      ? difference(a, b, metric, metric === "Cost" ? usd : fmt)
      : undefined;
  const requests = (title: string, q: Query = {}) =>
    show({
      title,
      query: {
        From: data.Day,
        Until: data.AsOf + 1,
        Snapshot: data.Snapshot,
        Outlet: true,
        ...q,
      },
    });
  function project(tab: "总览" | "费用变化" | "配置对比", id = "") {
    selectView("portfolio", { period: "今天" });
    selectView("project", id);
    selectView("projectTab", tab);
    if (tab === "费用变化")
      selectView("costRange", { enabled: false, start: "", end: "" });
    if (tab === "配置对比")
      selectView("pair", { a: pair?.[1]?.Key ?? "", b: pair?.[0]?.Key ?? "" });
    nav(Page.projects);
  }
  function diagnostics() {
    selectView("incidents", { period: "今天" });
    selectView("incidentFilters", { Offset: 0 });
    nav(Page.diagnostics);
  }
  const rank = (s: Slice) => {
    if (dim === "Project") project("总览", s.Key);
    else if (dim === "Client")
      requests(clientName(s.Key), s.Key ? { Client: s.Key } : { Shared: true });
    else requests(s.Label, { Target: s.Key });
  };
  const launch =
    state.LatestProject?.Entry ??
    Object.values(state.Clients ?? {}).find((l) => l.Revision);
  const tasks = state.Runs ?? [];
  const route =
    state.Route === -3
      ? "统一网关"
      : state.PlanID
        ? "ChatGPT 订阅"
        : state.Route === -1
          ? "别名路由"
          : ui.selected?.Name || "单供应商";
  const first = !data.Recent.length;
  return (
    <div className="activityHome workbench">
      {error && (
        <div role="alert" className="row">
          <small className="grow">读取失败，保留上一次概览。</small>
          <button onClick={reload}>重试</button>
        </div>
      )}
      {running && <InFlight open={open} />}
      <Alerts ui={ui} />
      {first && (
        <>
          <GettingStarted ui={ui} reload={reload} busy={busy} />
          <Connections ui={ui} />
        </>
      )}
      {!first && (
        <>
          <article className="homeSummary">
            <div className="row overviewHeading">
              <div className="grow">
                <h2>今日用量</h2>
                <small>
                  本机出口 · 截至 {new Date(data.AsOf).toLocaleTimeString()} ·
                  不含纯中转与设备自检
                </small>
              </div>
              <button
                onClick={() =>
                  daily({
                    Snapshot: data.Snapshot,
                    Day: data.Day,
                    AsOf: data.AsOf,
                  })
                }
              >
                成本优化与日报
              </button>
              <button
                className="compareToday"
                aria-pressed={compare}
                onClick={() => setCompare(!compare)}
              >
                <GitCompareArrows /> 对比昨日同期
              </button>
              <button
                className="bare"
                aria-label="刷新概览和最近活动"
                disabled={busy}
                title="重新汇总本机记录"
                onClick={reload}
              >
                <RefreshCw className={busy ? "spin" : ""} />
              </button>
            </div>
            <CostWatches nav={nav} refresh={refresh} />
            <div className="homeTiles">
              <Tile
                label="请求"
                value={fmt(a.Requests)}
                note={a.Completed + " 次完成 · " + a.Canceled + " 次取消"}
                delta={delta("Requests")}
                open={() => requests("今天的出口请求")}
              />
              <Tile
                label="已上报 Token"
                value={tokens(a)}
                note={a.Known + " / " + a.Requests + " 次有计量"}
                delta={delta("Tokens")}
                open={() => project("总览")}
              />
              <Tile
                label="预估费用"
                value={money(a)}
                note={a.Priced + " 次计价 · " + a.Subscription + " 次订阅"}
                delta={delta("Cost")}
                open={() => project("费用变化")}
              />
              <Tile
                label="异常与提示"
                value={fmt(a.Issues)}
                warn={a.Issues > 0}
                note={issueNote(a)}
                delta={delta("Issues")}
                open={diagnostics}
              />
            </div>
            {compare && !b.Requests && (
              <small role="status">昨日同期无请求，暂时无法对比。</small>
            )}
            {!a.Requests && (
              <small>今日暂无本机出口请求。下方仍可查看近期网关记录。</small>
            )}
            {!!t.Problems?.length && (
              <div className="homeProblems">
                <button className="bare" onClick={diagnostics}>
                  <AlertCircle />
                  查看 {a.Issues} 条异常与提示
                  <ArrowRight />
                </button>
                {t.Problems.slice(0, 2).map((p) => (
                  <Sample key={p.ID} id={p.ID}>
                    <time>{when(p.At)}</time>
                    <span title={p.Model}>{p.Model}</span>
                    <span>{p.Note}</span>
                  </Sample>
                ))}
              </div>
            )}
          </article>
          <WeeklyReminder
            day={data.Day}
            refresh={refresh}
            open={() => nav(Page.projects)}
          />
          <article className="homeActivity">
            <div className="row overviewHeading">
              <div
                className="sources segments"
                role="group"
                aria-label="概览视图"
              >
                <button
                  aria-pressed={!trends || !a.Requests}
                  onClick={() => showTrends(false)}
                >
                  最近活动
                </button>
                {!!a.Requests && (
                  <button
                    aria-pressed={trends}
                    onClick={() => showTrends(true)}
                  >
                    趋势与排行
                  </button>
                )}
              </div>
              <button
                className="bare"
                onClick={() => {
                  selectView("usage.source", "请求用途");
                  selectView("purposeRange", { period: "今天" });
                  selectView("purposeFilter", {});
                  nav(Page.usage);
                }}
              >
                请求用途
              </button>
              <button className="bare" onClick={() => nav(Page.usage)}>
                用量分析
                <ChevronRight />
              </button>
            </div>
            {trends && a.Requests ? (
              <div className="homeSplit">
                <div>
                  <Trend
                    series={t.Series}
                    open={(s) =>
                      requests("按小时查看 · " + when(s.From), {
                        From: s.From,
                        Until: Math.min(data.AsOf + 1, s.Until),
                      })
                    }
                  />
                </div>
                <div>
                  <div className="row">
                    <h2 className="grow">用量排行</h2>
                    <div className="sources segments">
                      {(["Project", "Target", "Client"] as const).map((k) => (
                        <button
                          key={k}
                          aria-pressed={dim === k}
                          onClick={() => choose(k)}
                        >
                          {
                            {
                              Project: "项目",
                              Target: "模型",
                              Client: "客户端",
                            }[k]
                          }
                        </button>
                      ))}
                    </div>
                  </div>
                  <small>按已上报 Token · 前 5 项</small>
                  <Rankings
                    items={
                      dim === "Project" ? t.Projects : (t.Ranks[dim] ?? [])
                    }
                    dim={dim}
                    total={a.Input + a.Output}
                    open={rank}
                  />
                </div>
              </div>
            ) : (
              <>
                <ActivityRows
                  rows={expanded ? data.Recent : data.Recent.slice(0, 4)}
                  open={open}
                />
                <div className="row recentFoot">
                  <small className="grow">按发起时间排列，含中转与自检</small>
                  {data.Recent.length > 4 && (
                    <button
                      className="bare"
                      aria-expanded={expanded}
                      onClick={() => expand(!expanded)}
                    >
                      {expanded
                        ? "收起"
                        : "显示最近 " + data.Recent.length + " 条"}
                    </button>
                  )}
                </div>
              </>
            )}
          </article>
          <div className="homeStatus" role="group" aria-label="网关与资源">
            <button onClick={() => nav(Page.gateway)}>
              <em className={running ? "green" : ""} />
              <span>
                <b className="gatewayIdentity">
                  <span title={running ? route : "网关"}>
                    {running ? route : "网关"}
                  </span>
                  <span>· {ui.status}</span>
                </b>
                <small>{running ? state.Address : "查看网关设置"}</small>
              </span>
            </button>
            <button onClick={() => nav(Page.clients)}>
              <Monitor />
              <span>
                <b>{data.ActiveClients} 个活跃客户端</b>
                <small>今日可识别</small>
              </span>
            </button>
            <button onClick={() => nav(Page.models)}>
              <Layers />
              <span>
                <b>{ui.directory.filter((m) => !m.Hidden).length} 个可见模型</b>
                <small>查看模型库</small>
              </span>
            </button>
            <button onClick={() => nav(Page.devices)}>
              <Network />
              <span>
                <b>设备共享</b>
                <small>{devices}</small>
              </span>
            </button>
          </div>
          <article className="homeReview">
            <div className="row overviewHeading">
              <h2 className="grow">项目与任务</h2>
              <button className="bare" onClick={() => nav(Page.clients)}>
                <Monitor />
                客户端接入
              </button>
              <button className="bare" onClick={() => nav(Page.tasks)}>
                <ListChecks />
                任务入口 {tasks.length}
              </button>
              <button onClick={() => ui.openLinked(Page.tasks, "")}>
                <Plus />
                新建任务
              </button>
            </div>
            <div className="homeLinks">
              <button
                aria-label="项目健康"
                onClick={() => {
                  selectView("projectTab", "健康分析");
                  selectView("healthProject", "");
                  selectView("projectDays", 7);
                  selectView("projectHealthSearch", "");
                  selectView("projectHealthSort", "变化");
                  nav(Page.projects);
                }}
              >
                <FolderKanban />
                <span className="grow">
                  <b>项目健康</b>
                  <small>比较最近两个完整的 7 天，复查上下文调整</small>
                </span>
                <ChevronRight />
              </button>
              <button onClick={() => project("配置对比")}>
                <GitCompareArrows />
                <span className="grow">
                  <b>配置对比</b>
                  <small>
                    {pair?.length === 2
                      ? clientName(pair[0].Client) +
                        " · " +
                        pair[1].Model +
                        " 与 " +
                        pair[0].Model +
                        " · 今日两个启动器版本"
                      : "按模型、账号和推理档位查看实际请求"}
                  </small>
                </span>
                <ChevronRight />
              </button>
              <button onClick={() => project("费用变化")}>
                <Radio />
                <span className="grow">
                  <b>费用变化</b>
                  <small>按模型与项目定位差额 · 对照昨日全天</small>
                </span>
                <ChevronRight />
              </button>
            </div>
            {launch && (
              <div className="row homeRevision">
                <b>
                  {state.LatestProject?.Project || "已配置入口"} ·{" "}
                  {launch.Model}
                </b>
                <small className="grow">{launchLabel(launch)}</small>
                {launch.Latest && (
                  <Sample id={launch.Latest.ID}>核对请求</Sample>
                )}
              </div>
            )}
            <Connections ui={ui} />
          </article>
        </>
      )}
      {report && (
        <Suspense fallback={<small role="status">正在打开消耗日报…</small>}>
          <DailySpend cutoff={report} close={() => daily(undefined)} />
        </Suspense>
      )}
      {drill && (
        <ActivityPanel
          title={drill.title}
          query={drill.query}
          providers={rows}
          close={() => show(undefined)}
        />
      )}
      {selected && (
        <RequestDetail
          row={selected}
          provider={rows.find((p) => p.ID === selected.Provider)?.Name}
          taskAction={
            <TaskReview task={selected.Task} providers={state.Providers} />
          }
          close={() => open(undefined)}
        />
      )}
    </div>
  );
}
