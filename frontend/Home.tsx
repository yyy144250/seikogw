import { LauncherStatus } from "./LauncherStatus";
import { recentIssues } from "./activityIssues";
import { ActivityPanel, TaskReview } from "./ActivityPanel";
import { useState, useEffect } from "react";
import { ArrowRight, AlertCircle, Plus, Monitor } from "lucide-react";
import { api } from "./desktop";
import type { DesktopUI } from "./useDesktop";
import { Page } from "./navigation";
import { clientName, type Overview } from "./activity";
import { Metrics, ActivityRows } from "./ActivityRows";
import { taskNotice } from "./runBudget";
import { quotaHint } from "./subscription";
import { RequestDetail } from "./RequestDetail";
import type { Call } from "./history";
import "./styles/activity.css";

function useOverview() {
  const [data, set] = useState<Overview>(),
    [error, fail] = useState(false);
  const [revision, change] = useState(0);
  const [checked, mark] = useState(0);
  useEffect(() => {
    let live = true,
      timer = 0,
      last: Overview | undefined;
    async function refresh() {
      try {
        if (!document.hidden) {
          const next = await api().Overview(
            last?.Today.Snapshot ?? 0,
            last?.Day ?? 0,
          );
          if (live) {
            if (next) set((last = next));
            mark(Date.now());
            fail(false);
          }
        }
      } catch {
        if (live) fail(true);
      }
      if (live) timer = window.setTimeout(refresh, 12000);
    }
    void refresh();
    return () => {
      live = false;
      clearTimeout(timer);
    };
  }, [revision]);
  return { data, error, checked, reload: () => change((n) => n + 1) };
}
export function Home({ ui }: { ui: DesktopUI }) {
  const { data, error, checked, reload } = useOverview();
  const { nav, state, rows, directory, run, running } = ui;
  const [outcome, filter] = useState<"failure" | "unknown">();
  const [selected, open] = useState<Call>();
  if (!state || !data)
    return (
      <p>
        {error ? "读取活动失败。" : "正在读取本机记录…"}
        {error && <button onClick={reload}>重试</button>}
      </p>
    );
  const clients = Object.entries(state.Clients ?? {});
  const issues = recentIssues(data.Recent);
  const managed = state.Managed ?? [];
  const disabled = rows.filter(
    (p) => p.Enabled && p.Keys?.length && !p.Keys.some((k) => k.Enabled),
  );
  const notice = state.Runs?.find(taskNotice);
  const failed = Object.values(ui.sourceStatus).filter(
    (v) => v.state === "failed",
  );
  const quota = ui.subscription && quotaHint(ui.subscription, Date.now());
  const configured = rows.length || ui.plans.length || directory.length;
  return (
    <div className="activityHome">
      {error && (
        <div className="error" role="alert">
          刷新失败，显示上次记录。
        </div>
      )}
      <div className="row">
        <button className="bare" onClick={() => nav(Page.gateway)}>
          <em className={running && state.Active ? "green" : ""} />
          网关{ui.status}
        </button>
        <button className="bare" onClick={() => nav(Page.models)}>
          目录中 {directory.filter((m) => !m.Hidden).length} 个可见模型
        </button>
        <div className="grow" />
        <button onClick={() => nav(Page.clients)}>
          <Monitor />
          客户端接入
        </button>
        <button
          className="primary"
          onClick={() => ui.openLinked(Page.tasks, "")}
        >
          <Plus />
          新建任务
        </button>
      </div>
      {!data.Recent.length && (
        <div className="hero">
          <div className="eyebrow">SEIKOGW</div>
          <h1>
            {!configured
              ? "开始使用本地网关"
              : !clients.length && !managed.length
                ? "连接你的开发工具"
                : "等待首次调用"}
          </h1>
          <p>
            添加模型来源，接入开发工具，再从工具发一条消息。经过网关的请求会显示在这里。
          </p>
          <button
            className="primary"
            onClick={() => nav(configured ? Page.clients : Page.providers)}
          >
            {configured ? "查看客户端接入" : "添加模型来源"}
            <ArrowRight />
          </button>
        </div>
      )}
      <article>
        <div className="row">
          <h2 className="grow">今天 · 本机网关</h2>
          {!!data.Today.Unconfirmed && (
            <button className="bare" onClick={() => filter("unknown")}>
              {data.Today.Unconfirmed} 条未确认 · 查看明细
            </button>
          )}
          {!!data.Today.Failures && (
            <button className="bad bare" onClick={() => filter("failure")}>
              <AlertCircle />
              {data.Today.Failures} 条失败 · 查看明细
            </button>
          )}
          <button className="bare" onClick={() => nav(Page.usage)}>
            用量分析 <ArrowRight />
          </button>
        </div>
        <small>统计更新于 {new Date(checked).toLocaleTimeString()} · 请求写入后刷新</small>
        <Metrics page={data.Today} />
      </article>
      {(clients.length > 0 ||
        !!managed.length ||
        !!disabled.length ||
        !!notice ||
        !!failed.length ||
        !!(running && !state.Active) ||
        quota?.includes("额度紧张")) && (
        <article className="attention">
          {clients.map(([id, l]) => (
            <div key={id}>
              <div className="row">
                <b>{clientName(id)}</b>
                <span className="grow">
                  <span className="launcherModel" title={l.Model}>{l.Model}</span>
                  <small>{l.Paused ? "已暂停" : "启动器已配置"}</small>
                </span>
                <button
                  disabled={
                    ui.busy || l.Paused || (!l.Account && !state.Active)
                  }
                  onClick={() => run(() => api().OpenClient(id))}
                >
                  选择项目启动
                </button>
              </div>
              <LauncherStatus entry={l} ui={ui} />
            </div>
          ))}
          {!!managed.length && (
            <button className="managed" onClick={() => nav(Page.clients)}>
              已配置 · {managed.map(clientName).join("、")} · 管理接入
            </button>
          )}
          {!!disabled.length && (
            <button onClick={() => nav(Page.providers)}>
              {disabled.map((p) => p.Name).join("、")} ·
              账号均已停用，查看供应商
            </button>
          )}
          {running && !state.Active && (
            <button onClick={() => nav(Page.gateway)}>
              转发暂停 · 查看网关
            </button>
          )}
          {failed.length > 0 && (
            <button onClick={() => nav(Page.models)}>
              {failed.length} 个模型来源同步失败 · 查看模型库
            </button>
          )}
          {quota?.includes("额度紧张") && (
            <button onClick={() => nav(Page.accounts)}>{quota}</button>
          )}
          {notice && (
            <button onClick={() => nav(Page.tasks)}>
              {notice.Task.Name} · {taskNotice(notice)} · 查看任务
            </button>
          )}
        </article>
      )}
      {outcome && (
        <ActivityPanel
          title="今日网关活动"
          query={{ From: data.Day, Until: data.Until, Outcome: outcome }}
          providers={rows}
          close={() => filter(undefined)}
        />
      )}
      {selected && (
        <RequestDetail
          row={selected}
          taskAction={
            <TaskReview task={selected.Task} providers={state.Providers} />
          }
          provider={rows.find((p) => p.ID === selected.Provider)?.Name}
          close={() => open(undefined)}
        />
      )}
      {data.Recent.length > 0 && (
        <article>
          <div className="row">
            <h2 className="grow">最近活动</h2>
            <small>按请求开始时间 · 仅含已记录的网关调用</small>
            <button className="bare" onClick={reload}>
              刷新活动
            </button>
          </div>
          {issues.length > 0 && (
            <details className="incident">
              <summary>
                最近 {data.Recent.length} 条中的异常 · {issues.length} 组 ·{" "}
                {issues[0].info.title}
              </summary>
              {issues.map(({ row, info, count, success }) => (
                <div className="row" key={row.ID}>
                  <div className="grow">
                    <b>
                      {info.title} · {row.Upstream || row.Model} ·{" "}
                      {row.Task?.ID
                        ? row.Task.Name + " " + row.Task.ID.slice(0, 8)
                        : clientName(row.Client)}{" "}
                      {count > 1 ? "× " + count : ""}
                    </b>
                    <small>
                      {success
                        ? "最近 8 条内有同条件成功记录"
                        : "恢复尚未验证 · " + info.hint}
                    </small>
                  </div>
                  {success && (
                    <button onClick={() => open(success)}>成功记录</button>
                  )}
                  <button onClick={() => open(row)}>查看异常</button>
                </div>
              ))}
            </details>
          )}
          <ActivityRows rows={data.Recent} open={open} />
        </article>
      )}
    </div>
  );
}
