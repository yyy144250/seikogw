import { lazy, Suspense } from "react";
import { PurposeUsage } from "./PurposeUsage";
import { useView } from "./Explore";
import { resumeCursor, type Cursor } from "./viewState";
import { projectKey } from "./projectIdentity";
import { ActivityPanel } from "./ActivityPanel";
import { ProviderHealth } from "./ProviderHealth";
import { Anomalies } from "./Anomalies";
import { CostComparison } from "./CostComparison";
import { DeviceUsage } from "./DeviceUsage";
import { Dimensions } from "./Dimensions";
import { RouteReport } from "./RouteReport";
import { OptimizationPanel } from "./OptimizationPanel";
import { SessionCosts } from "./CostBreakdown";
import { LocalUsage, type Snapshot } from "./LocalUsage";
import { Groups, Advice } from "./Reports";
import { Totals } from "./Totals";
import { period } from "./filters";
import { TaskPanel } from "./TaskPanel";
import { Diagnostics } from "./Diagnostics";
import { RequestList } from "./RequestList";
import { Simulator } from "./simulation";
import { useState, useEffect, useRef } from "react";
import { RefreshCw, Search, X } from "lucide-react";
import {
  exactFields,
  exactLookup,
  focusLabel,
  type ExactField,
  type UsageFocus,
} from "./usageFilters";
const TraceUsage = lazy(() => import("./TraceUsage").then((m) => ({ default: m.TraceUsage })));
export type Page = {
  Density?: import("./anomaly").Density;
  Rows: Call[];
  Snapshot: number;
  Count: number;
  Known: number;
  Tokens: number;
  Priced: number;
  Cost: number;
};
export type Call = {
  Purpose?: string;
  PurposeSource?: string;
  CodexBuiltin?: boolean;
  StreamRequested?: boolean;
  ReasoningReported?: boolean;
  Wire?: {
    OutputLimit?: string;
    Inbound: string;
    Truncated?: boolean;
    Attempts: { Protocol: string; Effort: string; Status: number; Fallback?: boolean; Relay?: boolean }[] | null;
  };
  Audit?: import("./anomaly").Audit;
  RelayOnly?: boolean;
  OriginDevice?: string;
  Inbound?: import("./contextShape").RecordedShape;
  Adapted?: import("./contextShape").RecordedShape;
  Client?: string;
  Route?: {
    Account: string;
    Model: string;
    Priority: number;
    Weight: number;
    Status: number;
  }[];
  AccountRef?: string;
  SourceKind?: string;
  Protocol?: string;
  OmittedTools?: number;
  Project: string;
  ProjectID?: string;
  ProjectSource?: "session" | "legacy" | "task" | "launcher" | "";
  Revision: string;
  Alert: string;
  Growth: number;
  Repeats: number;
  Carried: number;
  NewTools: number;
  RepeatedBytes: number;
  Requested?: { ID: string; Name: string }[];
  Tools:
    | {
        ID: string; // 工具调用 ID
        Name: string; // 工具名
        Action: string; // 参数摘要
        Result: string; // 结果摘要
        Bytes: number; // 原始字节数
      }[]
    | null;
  Task: { ID: string; Name: string }; // 请求开始时锁定的任务
  Session: string; // 会话摘要
  ID: string; // 请求 ID
  Path: string; // 客户端入口路径
  Model: string; // 客户端请求的模型
  Upstream: string; // 实际发给上游的模型
  At: number; // 开始时间，Unix 毫秒
  Provider: number; // 实际供应商 ID
  Input: number; // 输入 Token，含缓存
  Output: number; // 输出 Token，含推理
  Known: boolean; // 上游是否报告了用量
  CacheReported?: boolean;
  CacheWrite?: number;
  Cached: number; // 缓存读取 Token
  Reasoning: number; // 推理 Token
  Priced: boolean; // 是否已按单价估算出费用
  Cost: number; // 估算美元费用
  LauncherRevision?: string;
  ExpectedModel?: string;
  StreamEnd?: string;
  Generation?: string;
  Outcome?: string;
  Status: number; // 网关 状态
  Problem?: {
    Code: string;
    Title: string;
    Stage: string;
    Hint: string;
    UpstreamStatus: number;
  };
  Failure?: string; // 失败标签
  Attempts: number; // 上游尝试次数
  DurationMS: number; // 总耗时
  FirstMS: number; // 首段耗时
  Price: { Input: number; Cache: number; Output: number }; // 结算单价快照
};
export function History({
  offline,
  names,
  children,
  active,
  task,
  running,
  run,
}: {
  names: Map<number, string>;
  offline: React.ReactNode;
  children: React.ReactNode;
  active: string;
  task?: {
    Used: number;
    Spent: number;
    Limit: number;
    USD: number;
    Uncertain: boolean;
  };
  running: boolean;
  run: (fn: () => Promise<unknown>, message?: string) => unknown;
}) {
  const [field, pickField] = useState<ExactField>("ID");
  const [exact, lookup] = useState<ReturnType<typeof exactLookup>>();
  const [events, set] = useState<Call[]>([]),
    [q, search] = useView("usage.query", ""),
    [range, days] = useView("usage.range", 0),
    [error, fail] = useState("");
  const [tab, show] = useView("usage.tab", "概览"),
    [mode, source] = useView("usage.source", "桌面网关"),
    [snap, store] = useState<Snapshot | null>(null);
  const local=mode==="本地 Codex";
  const gateway=mode==="桌面网关";
  const [start, begin] = useView("usage.from", ""),
    [end, finish] = useView("usage.to", "");
  const [status, filterStatus] = useView<number | undefined>("usage.status", undefined);
  const [focus, select] = useView<UsageFocus | undefined>("usage.focus", undefined);
  const [saved, remember] = useView<(Cursor & { dates: ReturnType<typeof period> }) | undefined>("usage.cursor", undefined);
  function clearFilters() {
    pickField("ID");
    lookup(undefined);
    filterStatus(undefined);
    days(0);
    begin("");
    finish("");
    search("");
    select(undefined);
  }
  function reset() {
    remember(undefined);
    clearFilters();
    show("概览");
  }
  function details(key: string) {
    search(key);
    select(undefined);
    show("请求");
  }
  function drill(key: string, page: string) {
    select({ field: tab === "项目" ? "Project" : "Session", key });
    show(page);
  }
  const [page, report] = useState<Page>(),
    [offset, move] = useState(0);
  const seq = useRef(0);
  const scope = useRef("");
  const analysis = useRef<HTMLDivElement>(null);
  // Do not prepend new requests under the pointer or behind a detail dialog.
  const reading = () =>
    tab === "请求" && (
      !!analysis.current?.closest("main > section")?.scrollTop ||
      !!analysis.current?.querySelector("dialog[open]")
    );
  async function refresh(next = 0, snapshot = 0, automatic = false): Promise<void> {
    const current = ++seq.current;
    const key = JSON.stringify([range, start, end, local]);
    if (scope.current !== key) {
      report(undefined);
      set([]);
      move(0);
      const cursor = resumeCursor(scope.current ? undefined : saved, key);
      scope.current = key;
      next = cursor.offset;
      snapshot = cursor.snapshot;
    }
    try {
      // A rolling date boundary must stay fixed while paging the same snapshot.
      const dates = snapshot && snapshot === saved?.snapshot && key === saved.scope
        ? saved.dates : period(range, start, end);
      const data = await window.go.main.Desktop.UsagePage(
        dates.from,
        Number.isFinite(dates.until) ? dates.until : 8640000000000000,
        snapshot,
        next,
      );
      if (current !== seq.current || (automatic && reading())) return;
      if (next > 0 && next >= data.Count) return refresh();
      remember({scope: key, offset: next, snapshot: data.Snapshot, dates});
      report(data);
      move(next);
      set(data.Rows);
      fail("");
    } catch (e) {
      if (current === seq.current) fail(String(e));
    }
  }
  useEffect(() => {
    if (!gateway) return;
    refresh();
    return () => {
      seq.current++;
    };
  }, [gateway, range, start, end]);
  useEffect(() => {
    if (!gateway || offset || !page || page.Count > 1000) return;
    const t = setInterval(() => {
      if (!reading()) refresh(0, 0, true);
    }, 8000);
    return () => clearInterval(t);
  }, [gateway, offset, page, range, start, end, tab]);
  const { from, until } = gateway && page && saved?.snapshot === page.Snapshot && saved.scope === JSON.stringify([range, start, end, local])
    ? saved.dates : period(range, start, end);
  const data = local ? (snap?.Rows ?? []) : events;
  const rows = data.filter(
    (r) =>
      (status === undefined || r.Status === status) &&
      r.At >= from &&
      r.At < until &&
      (!focus || (focus.field === "Project" ? projectKey(r) : r[focus.field] || "") === focus.key) &&
      [
        r.Task.ID,
        r.Task.Name,
        r.Client ?? "",
        r.AccountRef ?? "",
        r.Project,
        r.Revision,
        r.Session,
        r.ID,
        r.Model,
        r.Path,
        r.Upstream,
        r.Failure ?? "",
        names.get(r.Provider) ?? "",
        String(r.Status),
      ].some((x) => x.toLowerCase().includes(q.trim().toLowerCase())),
  );

  function chooseView(name: string) {
    if (name === "会话" || name === "项目") {
      select(undefined);
      search("");
    }
    show(name);
  }
  const moreViews = ["任务", "项目", "上游异常", "路由", "维度"];
  const filtered = !!q || !!focus || status !== undefined || range !== 0;
  const refreshHint =
    page && page.Count > 1000
      ? "历史快照 · 刷新回到首页"
      : tab === "请求"
        ? "列表顶部每 8 秒刷新"
        : "每 8 秒刷新";
  return (
    <div className="analysis" ref={analysis}>
      <div className="row usageSources">
        <select
          aria-label="分析范围"
          value={mode}
          onChange={(e) => {
            source(e.target.value);
            reset();
          }}
        >
          <optgroup label="用量来源">
            {["桌面网关", "本地 Codex", "跨设备", "AI 应用"].map((name) => (
              <option key={name}>{name}</option>
            ))}
          </optgroup>
          <optgroup label="专题分析">
            {["请求用途", "费用变化", "供应商健康"].map((name) => (
              <option key={name}>{name}</option>
            ))}
          </optgroup>
        </select>
        {(gateway || local) && (
          <div className="row usageViews" role="group" aria-label="分析视图">
            {["概览", "请求", "会话", "上下文", "费用"].map((name) => (
              <button
                key={name}
                aria-pressed={tab === name}
                onClick={() => chooseView(name)}
              >
                {name}
              </button>
            ))}
            {gateway && (
              <select
                aria-label="更多视图"
                className={moreViews.includes(tab) ? "selected" : undefined}
                value={moreViews.includes(tab) ? tab : ""}
                onChange={(e) => chooseView(e.target.value)}
              >
                <option disabled value="">更多视图</option>
                {moreViews.map((name) => <option key={name}>{name}</option>)}
              </select>
            )}
          </div>
        )}
        {gateway && tab === "概览" && (
          <button className="bare traceJump" onClick={() => source("AI 应用")}>
            AI 应用 ↗
          </button>
        )}
        {gateway && (
          <button
            className="bare usageRefresh"
            onClick={() => refresh()}
            aria-label="刷新用量"
            title={refreshHint}
          >
            <span>{refreshHint}</span>
            <RefreshCw />
          </button>
        )}
      </div>
      {/* Preserve unsaved offline input across source switches. */}
      <div hidden={mode !== "跨设备"}>{offline}</div>
      {mode === "AI 应用" ? (
        <Suspense fallback={<p role="status">正在打开应用分析…</p>}>
          <TraceUsage />
        </Suspense>
      ) : mode === "请求用途" ? (
        <PurposeUsage names={names} />
      ) : mode === "跨设备" ? (
        <DeviceUsage />
      ) : mode === "费用变化" ? (
        <CostComparison />
      ) : mode === "供应商健康" ? (
        <ProviderHealth names={names} />
      ) : <>
      {local ? (
        <LocalUsage
          snap={snap}
          change={(s) => {
            store(s);
            reset();
          }}
        />
      ) : (
        error && <p className="error">{error}</p>
      )}
      <div className="usageFilters">
        <div className="row filters">
          <label className="row usageSearch">
            <Search aria-hidden="true" />
            <input
              type="search"
              autoCapitalize="none"
              autoCorrect="off"
              spellCheck={false}
              aria-label="搜索模型、会话、任务、项目"
              value={q}
              placeholder={
                gateway ? "本页搜索，或输入完整 ID 跨页查找" : "搜索模型、会话、任务、项目"
              }
              onChange={(e) => search(e.target.value)}
              onKeyDown={(e) => {
                if (!gateway || e.key !== "Enter" || e.repeat ||
                    e.nativeEvent.isComposing || e.keyCode === 229) return;
                e.preventDefault();
                lookup(exactLookup(field, q, from, until));
              }}
            />
          </label>
          <div className="row periods segments" role="group" aria-label="时间范围">
            {(
              [
                [-1, "今天"],
                [1, "24 小时"],
                [7, "7 天"],
                [30, "30 天"],
                [0, "全部"],
                [-2, "自定义"],
              ] as const
            ).map(([value, label]) => (
              <button
                key={value}
                aria-pressed={range === value}
                onClick={() => days(value)}
              >
                {label}
              </button>
            ))}
          </div>
        </div>
        {range === -2 && (
          <div className="row usageDates">
            <input
              type="date"
              aria-label="开始日期"
              value={start}
              onChange={(e) => begin(e.target.value)}
            />
            <span>至</span>
            <input
              aria-label="结束日期"
              type="date"
              value={end}
              onChange={(e) => finish(e.target.value)}
            />
            {from >= until && <small>日期范围无效</small>}
          </div>
        )}
        {filtered && (
          <div className="row usageMatches">
            {(local || page) && from < until && (
              <small role="status">
                {local ? "快照" : "本页"}匹配 {rows.length.toLocaleString()} 条
              </small>
            )}
            {status !== undefined && (
              <button onClick={() => filterStatus(undefined)} aria-label={"移除状态筛选 " + status}>
                状态 {status} <X />
              </button>
            )}
            {focus && (
              <button onClick={() => select(undefined)} aria-label={"移除筛选 " + focusLabel(focus)}>
                <span title={focusLabel(focus)}>{focusLabel(focus)}</span><X />
              </button>
            )}
            {gateway && q.trim() && (
              <div className="row usageExact">
                <select aria-label="精确匹配字段" value={field}
                  onChange={(e) => pickField(e.target.value as ExactField)}>
                  {Object.entries(exactFields).map(([key, label]) => (
                    <option key={key} value={key}>{label}</option>
                  ))}
                </select>
                <button
                  title="仅按时间和完整标识匹配，按回车查找"
                  disabled={!(from < until)}
                  onClick={() => lookup(exactLookup(field, q, from, until))}
                >
                  跨页精确查找
                </button>
              </div>
            )}
            <button className="bare" onClick={clearFilters}>清空筛选</button>
          </div>
        )}
        {exact && (
          <ActivityPanel title={exact.title} query={exact.query} close={() => lookup(undefined)} />
        )}
      </div>
      {!local && page && page.Count > 1000 && (
        <article>
          <h2>所选日期全量 · 不含搜索和明细筛选</h2>
          <p>
            {page.Count.toLocaleString()} 条 · {page.Known} 条已上报，共{" "}
            {page.Tokens.toLocaleString()} Token · {page.Priced} 条已计价{" "}
            {page.Priced ? "$" + page.Cost.toFixed(6) : ""}
          </p>
          <div className="row">
            <small className="grow">
              下方分析与诊断限本页 {offset + 1}–{offset + events.length} 条
            </small>
            <button
              disabled={!offset}
              onClick={() => refresh(offset - 1000, page.Snapshot)}
            >
              上一页
            </button>
            <button
              disabled={offset + 1000 >= page.Count}
              onClick={() => refresh(offset + 1000, page.Snapshot)}
            >
              下一页
            </button>
          </div>
        </article>
      )}
      {tab === "维度" && (
        <Dimensions
          rows={rows}
          open={(field, key) => {
            select({ field, key });
            show("请求");
          }}
        />
      )}
      {gateway && tab === "上游异常" && <Anomalies density={page?.Density} rows={rows} names={names} open={details} />}
      {tab === "路由" && <RouteReport rows={rows} open={details} />}
      {tab === "概览" && (
        <>
          <Totals
            open={details}
            status={(code) => {
              filterStatus(code);
              show("请求");
            }}
            rows={rows}
            names={names}
            local={local}
          />
          {!local && <OptimizationPanel rows={rows} open={details} />}
          {!local && (
            <SessionCosts names={names} rows={rows} open={(key) => drill(key, "上下文")} />
          )}
          {!local && children}
        </>
      )}
      {tab === "请求" && (
        <RequestList names={names} hasEvents={data.length > 0} rows={rows} search={details} />
      )}
      {(tab === "会话" || tab === "项目") && (
        <Groups
          pageOnly={tab === "会话" && gateway}
          rows={rows}
          project={tab === "项目"}
          open={(key) => drill(key, "请求")}
          chart={(key) => drill(key, "上下文")}
        />
      )}
      {tab === "上下文" && <Diagnostics rows={rows} search={details} gateway={gateway} />}
      {tab === "费用" && (
        <>
          <Advice rows={rows} open={details} />
          {!local && <Simulator rows={rows} />}
        </>
      )}
      {tab === "任务" && (
        <TaskPanel
          {...{ active, task, running, run, rows, refresh }}
          search={details}
        />
      )}
    </>}
    </div>
  );
}
