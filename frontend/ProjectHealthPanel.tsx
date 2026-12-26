import { useState } from "react";
import { ChevronRight, Folder, RefreshCw, Search } from "lucide-react";
import { api } from "./desktop";
import { ActivityPanel } from "./ActivityPanel";
import { ProjectHealthCase } from "./ProjectHealthCase";
import { useReport, useView } from "./Explore";
import { fmt, type Query } from "./activity";
import { money, tokens } from "./usageFacts";
import {
  projectTitle,
  leadingChange,
  comparison,
  displayRows,
  healthQuery,
  type HealthRow,
  type HealthReport,
  type SortKey,
} from "./projectHealth";
import "./styles/projectHealth.css";

const periods = [
  [0, "近 24 小时"],
  [7, "7 天"],
  [30, "30 天"],
] as const;

function rangeLabel({ Period: p }: HealthReport) {
  const date = (ms: number) =>
    new Date(ms).toLocaleString("zh-CN", {
      month: "numeric",
      day: "numeric",
      ...(p.Days ? {} : { hour: "2-digit", minute: "2-digit" }),
    });
  return (
    date(p.From) +
    " – " +
    date(p.Until - 1) +
    "  对比  " +
    date(p.Previous) +
    " – " +
    date(p.From - 1)
  );
}

export function ProjectHealth({ stamp }: { stamp: number }) {
  const [days, change] = useView("projectDays", 7);
  const [refresh, tick] = useState(0);
  const [query, open] = useState<Query>();
  const [selected, pick] = useView("healthProject", "");
  const { data, notice } = useReport([stamp, days, refresh], () =>
    api().ProjectHealth(days),
  );
  const current = data?.Rows.find((r) => r.Key === selected);
  const choose = (key: string) => {
    pick(key);
    requestAnimationFrame(() => {
      const el = key
        ? document.querySelector<HTMLElement>(".healthBack")
        : document.querySelector<HTMLElement>(
            '.projectHealthRow[data-id="' + selected + '"]',
          );
      el?.focus({ preventScroll: true });
      el?.scrollIntoView({ block: "nearest" });
    });
  };
  return (
    <div className="projectHealth">
      <div className="row projectPeriod">
        <div className="row segments" role="group" aria-label="比较周期">
          {periods.map(([v, t]) => (
            <button
              key={v}
              aria-pressed={days === v}
              onClick={() => {
                if (days !== v) {
                  pick("");
                  change(v);
                }
              }}
            >
              {t}
            </button>
          ))}
        </div>
        <small className="grow">{data && rangeLabel(data)}</small>
        <button
          className="bare"
          aria-label="刷新项目健康分析"
          onClick={() => tick((v) => v + 1)}
        >
          <RefreshCw />
        </button>
      </div>
      {notice}
      {data &&
        (current ? (
          <ProjectHealthCase
            key={current.Key}
            row={current}
            report={data}
            back={() => choose("")}
            open={open}
          />
        ) : (
          <HealthList
            report={data}
            choose={(row) => choose(row.Key)}
            open={open}
          />
        ))}
      {query && (
        <ActivityPanel
          title="项目请求明细"
          query={query}
          close={() => open(undefined)}
        />
      )}
    </div>
  );
}

function HealthList({
  report,
  choose,
  open,
}: {
  report: HealthReport;
  choose: (r: HealthRow) => void;
  open: (q: Query) => void;
}) {
  const [sort, order] = useView<SortKey>("projectHealthSort", "变化");
  const [filter, search] = useView("projectHealthSearch", "");
  const [limit, more] = useView("projectHealthLimit", 10);
  const rows = displayRows(report.Rows, filter, sort);
  const { covered, row, title } = leadingChange(report);
  const unassigned = report.Unassigned.After.Requests;
  const previousUnassigned = report.Unassigned.Before.Requests;
  const after = report.Assigned.After;
  const total = after.Requests + unassigned;
  return (
    <>
      {report.Rows.length > 0 ? (
        <>
          <article className="projectLead">
            <div>
              <small>
                本机出口 · {covered} / {report.Rows.length} 个项目可比较 Token
              </small>
              <h2>{title}</h2>
              {row ? (
                <button className="bare" onClick={() => choose(row)}>
                  {comparison(row)} Token · {row.Key} <ChevronRight />
                </button>
              ) : (
                <p>
                  {covered
                    ? "也可以按失败次数检查请求。"
                    : "两期都需要有请求，且每次都有 Token 计量。"}
                </p>
              )}
            </div>
            <div>
              <small>已归属请求</small>
              <b>{fmt(after.Requests)}</b>
              <small>共 {fmt(total)} 次</small>
            </div>
            <div>
              <small>已归属 Token</small>
              <b>{tokens(after)}</b>
              <small>{fmt(after.Known)} 次有计量</small>
            </div>
          </article>
          <article className="projectRanking">
            <div className="row">
              <h2 className="grow">项目对比</h2>
              <label className="projectFind">
                <Search aria-hidden />
                <input
                  type="search"
                  aria-label="搜索项目名或编号"
                  placeholder="项目名或编号"
                  value={filter}
                  onChange={(e) => search(e.target.value)}
                />
              </label>
              <div className="segments row" role="group" aria-label="项目排序">
                {(["变化", "用量", "失败"] as const).map((x) => (
                  <button
                    key={x}
                    aria-pressed={x === sort}
                    onClick={() => order(x)}
                  >
                    {x}
                  </button>
                ))}
              </div>
            </div>
            <div className="projectColumns" aria-hidden>
              <span>项目 / 本机编号</span>
              <span>本期 Token</span>
              <span>Token 变化</span>
              <span>失败 / 请求</span>
              <span>已计价</span>
              <span />
            </div>
            {rows.slice(0, limit).map((x) => (
              <button
                className="projectColumns projectHealthRow"
                data-id={x.Key}
                key={x.Key}
                onClick={() => choose(x)}
              >
                <span>
                  <Folder aria-hidden />
                  <span>
                    <b>{projectTitle(x)}</b>
                    <small>{x.Key}</small>
                  </span>
                </span>
                <span>
                  {tokens(x.After)}
                  {x.After.Known < x.After.Requests && !!x.After.Known && (
                    <small>部分计量</small>
                  )}
                </span>
                <span className={x.Tokens ? "projectDelta" : "projectGap"}>
                  {comparison(x)}
                </span>
                <span>
                  {x.After.Requests ? (
                    <>
                      <strong
                        className={x.After.FailedCalls ? "caseError" : ""}
                      >
                        {x.After.FailedCalls}
                      </strong>{" "}
                      / {fmt(x.After.Requests)}
                    </>
                  ) : (
                    "—"
                  )}
                </span>
                <span>
                  {money(x.After)}
                  {x.After.Priced > 0 && x.After.Priced < x.After.Requests && (
                    <small>部分计价</small>
                  )}
                </span>
                <ChevronRight aria-hidden />
              </button>
            ))}
            {!rows.length && (
              <div className="row">
                <p className="grow">没有匹配的项目</p>
                <button className="bare" onClick={() => search("")}>
                  清空搜索
                </button>
              </div>
            )}
            {rows.length > limit && (
              <button className="bare" onClick={() => more(limit + 10)}>
                再看 {Math.min(rows.length - limit, 10)} 个项目
              </button>
            )}
          </article>
        </>
      ) : (
        <article className="projectEmpty">
          <h2>
            {total || previousUnassigned
              ? "这两期还没有已归属的请求"
              : "这两期暂无本机出口请求"}
          </h2>
          <p>
            在「会话」里关联已有记录，或从「客户端接入」打开项目专属终端。共享入口不会根据目录名猜测项目。
          </p>
        </article>
      )}
      {!!(unassigned || previousUnassigned) && (
        <div className="row projectUnassigned">
          <small className="grow">
            未归属请求 · 本期 {fmt(unassigned)} 次，上期{" "}
            {fmt(previousUnassigned)} 次。单独统计。
          </small>
          {!!previousUnassigned && (
            <button
              className="bare"
              onClick={() => open(healthQuery(report, "-", "before"))}
            >
              核对上期 <ChevronRight />
            </button>
          )}
          {!!unassigned && (
            <button
              className="bare"
              onClick={() => open(healthQuery(report, "-"))}
            >
              核对本期 <ChevronRight />
            </button>
          )}
        </div>
      )}
      <small>
        本机出口排除纯中转和连接自检。7 天与 30 天均统计到昨天，近 24
        小时包含今天。
      </small>
    </>
  );
}
