import { useState, useEffect, type ReactNode } from "react";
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
  Radio,
  Server,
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
import { type HomeReport, difference } from "./homeFacts";
import "./styles/activity.css";
import "./styles/home.css";

import { useProjectUpdates } from "./Explore";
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
  return { data, error, devices, busy, reload: () => reload((v) => v + 1) };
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
  delta: string;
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
      <small>{delta}</small>
    </button>
  );
}

function Setup({ ui }: { ui: DesktopUI }) {
  const source = !!(ui.rows.length || ui.plans.length || ui.directory.length);
  const connected = !!(
    Object.keys(ui.state?.Clients ?? {}).length ||
    ui.state?.Managed?.length ||
    ui.state?.LatestProject
  );
  return (
    <article className="homeSetup">
      <h2>
        {!source
          ? "连接第一个模型来源"
          : !connected
            ? "接入开发工具"
            : "等待首次调用"}
      </h2>
      <p>
        添加模型来源，选择客户端和模型，再从客户端发一条日常请求。这里会显示它走的线路、用量和响应结果。
      </p>
      <button
        className="primary"
        onClick={() => ui.nav(source ? Page.clients : Page.providers)}
      >
        {source ? "打开客户端接入" : "添加模型来源"}
        <ArrowRight />
      </button>
    </article>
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
  if (ui.running && !ui.state?.Active)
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
          {title}
        </button>
      ))}
    </div>
  ) : null;
}

export function Home({ ui }: { ui: DesktopUI }) {
  const { data, error, devices, busy, reload } = useHome();
  const { state, nav, running, rows } = ui;
  const [dim, choose] = useView<"Project" | "Target" | "Client">(
    "homeRank",
    "Project",
  );
  const [drill, show] = useState<{ title: string; query: Query }>();
  const [selected, open] = useState<Call>();
  if (!state || !data)
    return (
      <div role="status">
        {error || ui.error ? (
          <>
            <p>无法读取本机概览。</p>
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
      </div>
    );
  const { Today: t, Previous: b, Launches: pair } = data;
  const a = t.Summary;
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
      <div className="homeStatus">
        <button onClick={() => nav(Page.gateway)}>
          <Server />
          <span>
            <b>
              <em className={running && state.Active ? "green" : ""} />
              {running ? route : "网关"} · {ui.status}
            </b>
            <small>{running ? state.Address : "查看网关设置"}</small>
          </span>
        </button>
        <button onClick={() => nav(Page.clients)}>
          <Monitor />
          <span>
            <b>活跃客户端 {data.ActiveClients}</b>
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
      {error && (
        <div role="alert" className="row">
          <small className="grow">读取失败，保留上一次概览。</small>
          <button onClick={reload}>重试</button>
        </div>
      )}
      <Alerts ui={ui} />
      {first && <Setup ui={ui} />}
      <article className="homeSummary">
        <div className="row">
          <h2>今天</h2>
          <small className="grow">
            本机出口 · 截至 {new Date(data.AsOf).toLocaleTimeString()} ·
            不含纯中转与设备自检
          </small>
          <button className="bare" onClick={() => nav(Page.usage)}>
            用量分析
            <ChevronRight />
          </button>
          <button
            className="bare"
            aria-label="刷新概览"
            disabled={busy}
            title="重新汇总本机记录"
            onClick={reload}
          >
            <RefreshCw />
          </button>
        </div>
        <div className="homeTiles">
          <Tile
            label="请求"
            value={fmt(a.Requests)}
            note={a.Completed + " 次完成 · " + a.Canceled + " 次取消"}
            delta={difference(a, b, "Requests", fmt)}
            open={() => requests("今天的出口请求")}
          />
          <Tile
            label="已上报 Token"
            value={tokens(a)}
            note={a.Known + " / " + a.Requests + " 次有计量"}
            delta={difference(a, b, "Tokens", fmt)}
            open={() => project("总览")}
          />
          <Tile
            label="已计价估算"
            value={money(a)}
            note={a.Priced + " 次计价 · " + a.Subscription + " 次订阅"}
            delta={difference(a, b, "Cost", usd)}
            open={() => project("费用变化")}
          />
          <Tile
            label="异常与提示"
            value={fmt(a.Issues)}
            warn={a.Issues > 0}
            note={a.Truncated + " 次截断 · " + a.Limited + " 次限流"}
            delta={difference(a, b, "Issues", fmt)}
            open={diagnostics}
          />
        </div>
      </article>
      {!!a.Requests && (
        <div className="homeSplit">
          <article>
            <Trend
              series={t.Series}
              open={(s) =>
                requests("按小时查看 · " + when(s.From), {
                  From: s.From,
                  Until: Math.min(data.AsOf + 1, s.Until),
                })
              }
            />
          </article>
          <article>
            <div className="row">
              <h2 className="grow">用量排行</h2>
              <div className="sources">
                {(["Project", "Target", "Client"] as const).map((k) => (
                  <button
                    key={k}
                    aria-pressed={dim === k}
                    onClick={() => choose(k)}
                  >
                    {{ Project: "项目", Target: "模型", Client: "客户端" }[k]}
                  </button>
                ))}
              </div>
            </div>
            <small>按已上报 Token · 前 5 项</small>
            <Rankings
              items={dim === "Project" ? t.Projects : (t.Ranks[dim] ?? [])}
              dim={dim}
              total={a.Input + a.Output}
              open={rank}
            />
          </article>
        </div>
      )}
      {!first && !a.Requests && (
        <small>今日暂无本机出口请求。下方仍可查看近期网关记录。</small>
      )}
      <article className="homeReview">
        <div className="row">
          <h2 className="grow">用后核对</h2>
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
        {!!t.Problems?.length && (
          <div className="homeProblems">
            <button className="bare" onClick={diagnostics}>
              今日异常与提示 {a.Issues} 条 · 去诊断
              <ArrowRight />
            </button>
            {t.Problems.slice(0, 2).map((p) => (
              <Sample key={p.ID} id={p.ID}>
                {when(p.At)} · {p.Model} · {p.Note}
              </Sample>
            ))}
          </div>
        )}
        <div className="homeLinks">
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
              {state.LatestProject?.Project || "已配置入口"} · {launch.Model}
            </b>
            <small className="grow">{launchLabel(launch)}</small>
            {launch.Latest && <Sample id={launch.Latest.ID}>核对请求</Sample>}
          </div>
        )}
        <Connections ui={ui} />
      </article>
      {!first && (
        <article>
          <div className="row">
            <h2 className="grow">最近活动</h2>
            <small>含中转与自检，按请求发起时间排列</small>
            <button className="bare" onClick={reload}>
              刷新活动
            </button>
          </div>
          <ActivityRows rows={data.Recent} open={open} />
        </article>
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
