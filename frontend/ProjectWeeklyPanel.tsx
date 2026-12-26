import { useEffect, useState, type MouseEvent } from "react";
import { reportBoundary } from "./weeklyNotice";
import {
  ArrowDownRight,
  ArrowUpRight,
  AlertCircle,
  ChevronLeft,
  ChevronRight,
  RefreshCw,
  Layers,
} from "lucide-react";
import { api } from "./desktop";
import { useReport, useView } from "./Explore";
import { fmt, type Query } from "./activity";
import { ActivityPanel } from "./ActivityPanel";
import { ProjectHealthCase } from "./ProjectHealthCase";
import { WeeklyCopy } from "./WeeklyCopy";
import { money, tokens } from "./usageFacts";
import {
  comparison,
  projectTitle,
  healthQuery,
  type HealthRow,
} from "./projectHealth";
import {
  weekRange,
  weeklyFact,
  chartDays,
  weekHeadline,
  oldestWeek,
  type WeeklyUnit,
  type WeeklyReport,
  type WeeklySignal,
} from "./projectWeekly";
import "./styles/projectWeekly.css";

// A relative week can change while the window is open or asleep. Don't
// replace the underlying report while someone is checking a nested dialog.
function useReportBoundary(rolling: boolean) {
  const [now, setNow] = useState(Date.now);
  useEffect(() => {
    let timer = 0;
    const check = () => {
      clearTimeout(timer);
      const next = new Date();
      next.setHours(24, 0, 0, 0);
      const blocked = !!document.querySelector("dialog[open]");
      if (!blocked) setNow(Date.now());
      timer = window.setTimeout(
        check,
        blocked ? 5000 : Math.max(1000, next.getTime() - Date.now()),
      );
    };
    check();
    window.addEventListener("focus", check);
    document.addEventListener("visibilitychange", check);
    return () => {
      clearTimeout(timer);
      window.removeEventListener("focus", check);
      document.removeEventListener("visibilitychange", check);
    };
  }, []);
  return reportBoundary(now, rolling);
}

export function ProjectWeeklyPanel({ stamp }: { stamp: number }) {
  const [offset, select] = useView("weeklyOffset", 0);
  const [refresh, tick] = useState(0);
  const rolling = offset === -1;
  const boundary = useReportBoundary(rolling);
  const { data, notice } = useReport([stamp, offset, refresh, boundary], () =>
    api().ProjectWeekly(offset),
  );
  return (
    <div className="projectHealth projectWeekly">
      <div className="row weeklyToolbar">
        <div className="row segments" role="group" aria-label="周报范围">
          <button aria-pressed={!rolling} onClick={() => select(0)}>
            自然周
          </button>
          <button aria-pressed={rolling} onClick={() => select(-1)}>
            近 7 天
          </button>
        </div>
        <div className="row weekSelect">
          {!rolling && (
            <button
              aria-label="前一周"
              disabled={offset >= oldestWeek}
              onClick={() => select(offset + 1)}
            >
              <ChevronLeft />
            </button>
          )}
          <span aria-live="polite">
            {data ? weekRange(data.Period.From, data.Period.Until) : "加载中…"}
          </span>
          {!rolling && (
            <button
              aria-label="后一周"
              disabled={!offset}
              onClick={() => select(offset - 1)}
            >
              <ChevronRight />
            </button>
          )}
        </div>
        <div className="grow" />
        {data && <WeeklyCopy report={data} />}
        <button
          className="bare"
          aria-label="刷新周报"
          onClick={() => tick(refresh + 1)}
        >
          <RefreshCw />
        </button>
      </div>
      {notice}
      {data && <Report key={offset} report={data} />}
    </div>
  );
}

function Report({ report: r }: { report: WeeklyReport }) {
  const { After: a } = r.Assigned;
  const [query, open] = useState<Query>();
  const [detail, select] = useState<{
    row: HealthRow;
    origin: HTMLButtonElement;
    top: number;
  }>();
  function inspect(row: HealthRow, e: MouseEvent<HTMLButtonElement>) {
    const origin = e.currentTarget;
    select({
      row,
      origin,
      top: origin.closest("main > section")?.scrollTop ?? 0,
    });
    requestAnimationFrame(() => {
      const back = origin
        .closest(".projectWeekly")
        ?.querySelector<HTMLButtonElement>(".healthBack");
      back?.focus({ preventScroll: true });
      back?.scrollIntoView({ block: "start" });
    });
  }
  function back() {
    if (!detail) return;
    select(undefined);
    requestAnimationFrame(() => {
      const section = detail.origin.closest("main > section");
      if (section) section.scrollTop = detail.top;
      detail.origin.focus({ preventScroll: true });
    });
  }
  const [more, expand] = useState(false);
  const rows = new Map(
    r.Rows.map((row, i) => [row.Key, { row, alias: "P" + (i + 1) }]),
  );
  return (
    <>
      {detail && (
        <ProjectHealthCase
          report={r}
          row={detail.row}
          open={open}
          back={back}
          backLabel="返回项目周报"
        />
      )}
      <div hidden={!!detail}>
        <div className="weeklyReport">
          <article className="weekSummary">
            <div className="weekTotals">
              <small>
                {r.Offset < 0
                  ? "截至昨天"
                  : r.Offset === 0
                    ? "上周"
                    : "历史周报"}{" "}
                · 对比 {weekRange(r.Period.Previous, r.Period.From)}
              </small>
              <h2>{weekHeadline(r)}</h2>
              {r.Active > 0 && (
                <div className="weekFigures">
                  <div>
                    <small>已归属请求</small>
                    <b>{fmt(a.Requests)}</b>
                    <small>{a.FailedCalls} 次明确失败</small>
                  </div>
                  <div>
                    <small>已上报 Token</small>
                    <b>{tokens(a)}</b>
                    <small>
                      {a.Known}/{a.Requests} 次有计量
                    </small>
                  </div>
                  <div>
                    <small>本期活跃项目</small>
                    <b>{r.Active}</b>
                    <small>
                      共 {r.Rows.length} 个 · {r.Comparable} 个可比
                    </small>
                  </div>
                  <div>
                    <small>已计价金额</small>
                    <b>{money(a)}</b>
                    <small>
                      {a.Priced}/{a.Requests} 次已计价
                    </small>
                  </div>
                </div>
              )}
              {!r.Rows.length && (
                <p>
                  可以在「会话」关联已有请求，或在「客户端接入」选择项目启动终端。刚接入时，切换到近
                  7 天查看截至昨天的记录。
                </p>
              )}
            </div>
            {r.Rows.length > 0 && <WeekChart report={r} />}
          </article>
          {r.Signals.length > 0 ? (
            <article className="weekFocus">
              <h2>
                值得关注 <small>· {r.Signals.length} 条</small>
              </h2>
              {(more ? r.Signals : r.Signals.slice(0, 3)).map((s) => {
                const item = rows.get(s.Key);
                return (
                  item && (
                    <Signal
                      key={s.Key + s.Kind}
                      signal={s}
                      name={projectTitle(item.row)}
                      alias={item.alias}
                      view={(e) => {
                        if (s.Kind === "failures") {
                          e.currentTarget.focus({ preventScroll: true });
                          open({
                            ...healthQuery(r, item.row.Key),
                            Outcome: "failure",
                          });
                        } else inspect(item.row, e);
                      }}
                    />
                  )
                );
              })}
              {r.Signals.length > 3 && (
                <button
                  className="bare"
                  aria-expanded={more}
                  onClick={() => expand(!more)}
                >
                  {more ? "收起" : "再看 " + (r.Signals.length - 3) + " 条"}
                </button>
              )}
            </article>
          ) : (
            r.Active > 0 && (
              <small>
                本期没有触发提醒。用量比较需要两期各至少 3
                次请求、计量完整且变化明显。明确失败达到 2 次会单列。
              </small>
            )
          )}
          {rows.size > 0 && (
            <article className="weeklyProjects">
              <h2>项目明细</h2>
              <div className="weeklyColumns">
                <span>项目 / 临时代号</span>
                <span>上期 Token</span>
                <span>本期 Token</span>
                <span>用量变化</span>
                <span>失败 / 请求</span>
              </div>
              {Array.from(rows.values(), ({ row, alias }) => (
                <button
                  key={row.Key}
                  className="weeklyColumns weeklyRow"
                  onClick={(e) => inspect(row, e)}
                >
                  <span>
                    <i>{alias}</i>
                    <b>{projectTitle(row)}</b>
                    <small>{row.Key}</small>
                  </span>
                  <span>{tokens(row.Before)}</span>
                  <span>{tokens(row.After)}</span>
                  <span>{comparison(row)}</span>
                  <span>
                    {row.After.FailedCalls} / {row.After.Requests}
                  </span>
                </button>
              ))}
            </article>
          )}
          <small>
            本机出口 · 纯中转和连接自检已排除。未归属请求单列，上期{" "}
            {r.Unassigned.Before.Requests} 次，本期{" "}
            {r.Unassigned.After.Requests} 次。计量不全只显示已知小计。
            {(["before", "after"] as const).map((side) => {
              const before = side === "before";
              if (!r.Unassigned[before ? "Before" : "After"].Requests)
                return null;
              return (
                <button
                  key={side}
                  className="bare"
                  onClick={() => open(healthQuery(r, "-", side))}
                >
                  核对{before ? "上期" : "本期"}未归属
                </button>
              );
            })}
          </small>
        </div>
      </div>
      {query && (
        <ActivityPanel
          title="周报请求明细"
          query={query}
          close={() => open(undefined)}
        />
      )}
    </>
  );
}

function Signal({
  signal: s,
  name,
  alias,
  view,
}: {
  signal: WeeklySignal;
  name: string;
  alias: string;
  view: (event: MouseEvent<HTMLButtonElement>) => void;
}) {
  const Icon =
    s.Kind === "failures"
      ? AlertCircle
      : s.Kind === "mean_down"
        ? ArrowDownRight
        : s.Kind === "volume_up"
          ? Layers
          : ArrowUpRight;
  return (
    <div className="weeklySignal" data-kind={s.Kind}>
      <Icon aria-hidden />
      <div>
        <b>
          {name} <small>{alias}</small>
        </b>
        <span>{weeklyFact(s.Fact)}</span>
        <details>
          <summary>判断依据与下一步</summary>
          <p>{weeklyFact(s.Evidence)}</p>
          <p>{s.Action}</p>
        </details>
      </div>
      <button className="bare" onClick={view}>
        {s.Kind === "failures" ? "查看失败请求" : "查看项目"}
        <ChevronRight />
      </button>
    </div>
  );
}

function WeekChart({ report: r }: { report: WeeklyReport }) {
  const [unit, set] = useState<WeeklyUnit>("请求");
  const { days, peak } = chartDays(r, unit);
  const [picked, pick] = useState<number>();
  const label = (ms: number) =>
    new Date(ms).toLocaleDateString("zh-CN", {
      month: "numeric",
      day: "numeric",
    });
  const count = (n: number | null) => (n === null ? "—" : fmt(n));
  const info = (i: number) =>
    label(days[i].From) +
    " · 上期 " +
    count(days[i].before) +
    " · 本期 " +
    count(days[i].after);
  return (
    <div className="weekChart">
      <div className="row">
        <div className="grow weekLegend">
          <i />
          上期
          <i />
          本期
        </div>
        <div className="segments row" role="group" aria-label="每日对比指标">
          {(["请求", "Token"] as const).map((x) => (
            <button key={x} aria-pressed={unit === x} onClick={() => set(x)}>
              {x}
            </button>
          ))}
        </div>
      </div>
      <div className="weekBars">
        {days.map(({ From, before, after }, i) => (
          <button
            key={From}
            aria-label={info(i)}
            aria-pressed={picked === i}
            onClick={() => pick(picked === i ? undefined : i)}
          >
            <span>
              {[before, after].map((n, j) => (
                <i
                  key={j}
                  style={{
                    height: n ? Math.max(2, (100 * n) / peak) + "%" : 0,
                  }}
                />
              ))}
            </span>
            <small>
              {
                ["一", "二", "三", "四", "五", "六", "日"][
                  (new Date(From).getDay() + 6) % 7
                ]
              }
            </small>
          </button>
        ))}
      </div>
      <small aria-live="polite">
        {picked !== undefined
          ? info(picked)
          : unit === "请求"
            ? "点星期对比当天与上周同日的请求数"
            : "点星期看用量，缺少计量的日期不画柱"}
      </small>
    </div>
  );
}
