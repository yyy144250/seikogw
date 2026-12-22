// history.tsx：读取最近用量记录，组合任务、会话、诊断、模拟和本地 Codex 快照。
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
import { useState, useEffect } from "react";
import { RefreshCw, Search } from "lucide-react";
export type Call = {
  AccountRef?: string; // 脱敏账号引用
  SourceKind?: string; // 来源类型：api、subscription 或 anonymous
  Protocol?: string; // 实际发给上游的路径
  OmittedTools?: number; // 转换时省略的可选工具数量
  Project: string; // 关联仓库目录名
  Revision: string; // 关联时的 Git HEAD
  Alert: string; // 诊断提示
  Growth: number; // 相对上一条已知输入的 Token 增量
  Repeats: number; // 参数和结果都重复的工具调用次数
  Carried: number; // 历史中已出现、本轮再次携带的工具调用数
  NewTools: number; // 本条记录中首次出现的工具调用数
  RepeatedBytes: number; // 重复工具结果的字节数
  Requested?: { ID: string; Name: string }[]; // 模型本轮新提出的工具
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
  Cached: number; // 缓存读取 Token
  Reasoning: number; // 推理 Token
  Priced: boolean; // 是否已按单价估算出费用
  Cost: number; // 估算美元费用
  Status: number; // HTTP 状态
  Failure?: string; // 失败标签
  Attempts: number; // 上游尝试次数
  DurationMS: number; // 总耗时
  FirstMS: number; // 首段耗时
  Price: { Input: number; Cache: number; Output: number }; // 结算单价快照
};
export function History({
  names,
  children,
  active,
  task,
  running,
  run,
}: {
  names: Map<number, string>;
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
  const [events, set] = useState<Call[]>([]),
    [q, search] = useState(""),
    [range, days] = useState(0),
    [error, fail] = useState("");
  const [tab, show] = useState("概览"),
    [local, source] = useState(false),
    [snap, store] = useState<Snapshot | null>(null);
  const [start, begin] = useState(""),
    [end, finish] = useState("");
  const [status, filterStatus] = useState<number>();
  const [focus, select] = useState<{
    field: "Session" | "Project";
    key: string;
  }>();
  function reset() {
    filterStatus(undefined);
    days(0);
    begin("");
    finish("");
    search("");
    select(undefined);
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
  async function refresh() {
    try {
      set(await window.go.main.Desktop.History());
      fail("");
    } catch (e) {
      fail(String(e));
    }
  }
  useEffect(() => {
    if (local) return;
    refresh();
    const t = setInterval(refresh, 8000);
    return () => clearInterval(t);
  }, [local]);
  const { from, until } = period(range, start, end);
  const data = local ? (snap?.Rows ?? []) : events;
  const rows = data.filter(
    (r) =>
      (status === undefined || r.Status === status) &&
      r.At >= from &&
      r.At < until &&
      (!focus || r[focus.field] === focus.key) &&
      [
        r.Task.ID,
        r.Task.Name,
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

  const tabs = local
    ? ["概览", "请求", "会话", "上下文", "费用"]
    : ["概览", "请求", "会话", "上下文", "费用", "任务", "项目"];
  return (
    <div className="analysis">
      <div className="row switcher">
        {["桌面网关", "本地 Codex"].map((text, i) => (
          <button
            key={text}
            aria-pressed={local === !!i}
            onClick={() => {
              source(!!i);
              reset();
            }}
          >
            {text}
          </button>
        ))}
        <div className="grow" />
        {!local && (
          <>
            <small>最近 1,000 条 · 每 8 秒刷新</small>
            <button onClick={refresh} aria-label="刷新">
              <RefreshCw />
            </button>
          </>
        )}
      </div>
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
      <article className="controls">
        <div className="row switcher">
          {tabs.map((t) => (
            <button
              key={t}
              aria-pressed={tab === t}
              onClick={() => {
                if (t === "会话" || t === "项目") {
                  select(undefined);
                  search("");
                }
                show(t);
              }}
            >
              {t}
            </button>
          ))}
        </div>
        <div className="row filters">
          <label className="row usageSearch">
            <Search aria-hidden="true" />
            <input
              type="search"
              aria-label="搜索模型、会话、任务、项目"
              value={q}
              placeholder="搜索模型、会话、任务、项目"
              onChange={(e) => search(e.target.value)}
            />
          </label>
          <div className="row switcher periods" aria-label="时间范围">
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
        {status !== undefined && (
          <button onClick={() => filterStatus(undefined)}>
            状态 {status} ×
          </button>
        )}
        {focus && (
          <button onClick={() => select(undefined)}>{focus.key} ×</button>
        )}
      </article>
      {tab === "概览" && (
        <>
          <Totals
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
            <SessionCosts rows={rows} open={(key) => drill(key, "上下文")} />
          )}
          {!local && children}
        </>
      )}
      {tab === "请求" && (
        <RequestList hasEvents={data.length > 0} rows={rows} search={details} />
      )}
      {(tab === "会话" || tab === "项目") && (
        <Groups
          rows={rows}
          project={tab === "项目"}
          open={(key) => drill(key, "请求")}
          chart={(key) => drill(key, "上下文")}
        />
      )}
      {tab === "上下文" && <Diagnostics rows={rows} search={details} />}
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
    </div>
  );
}
