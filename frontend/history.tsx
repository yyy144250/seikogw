import { TaskPanel } from "./TaskPanel";
import { Diagnostics } from "./Diagnostics";
import { RequestList } from "./RequestList";
import { Simulator } from "./simulation";
import { useState, useEffect } from "react";
import { RefreshCw, Search } from "lucide-react";
export type Call = {
  Project: string;
  Revision: string;
  Alert: string;
  Growth: number;
  Repeats: number;
  Carried: number;
  NewTools: number;
  RepeatedBytes: number;
  Tools:
    | {
        ID: string;
        Name: string;
        Action: string;
        Result: string;
        Bytes: number;
      }[]
    | null;
  Task: { ID: string; Name: string };
  Session: string;
  ID: string;
  Path: string;
  Model: string;
  Upstream: string;
  At: number;
  Provider: number;
  Input: number;
  Output: number;
  Known: boolean;
  Cached: number;
  Reasoning: number;
  Priced: boolean;
  Cost: number;
  Status: number;
  Attempts: number;
  DurationMS: number;
  FirstMS: number;
  Price: { Input: number; Cache: number; Output: number };
};
const money = (v: number) => "$" + v.toFixed(6);
const fmt = (n: number) => n.toLocaleString();
export function History({
  active,
  task,
  running,
  run,
}: {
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
  async function refresh() {
    try {
      set(await window.go.main.Desktop.History());
      fail("");
    } catch (e) {
      fail(String(e));
    }
  }
  useEffect(() => {
    refresh();
    const t = setInterval(refresh, 8000);
    return () => clearInterval(t);
  }, []);
  const rows = events.filter(
    (r) =>
      (!range || r.At >= Date.now() - range * 86400000) &&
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
        String(r.Status),
      ].some((x) => x.toLowerCase().includes(q.trim().toLowerCase())),
  );
  const sum = (f: (c: Call) => number) => rows.reduce((n, r) => n + f(r), 0);
  const priced = rows.filter((r) => r.Priced).length;
  const cost = sum((r) => r.Cost);
  const modelNames = [...new Set(rows.map((r) => r.Upstream || r.Model))];
  const bars = modelNames
    .map((n) => ({
      n,
      v: sum((r) =>
        (r.Upstream || r.Model) === n && r.Known ? r.Input + r.Output : 0,
      ),
    }))
    .sort((a, b) => b.v - a.v)
    .slice(0, 6);
  return (
    <div className="analysis">
      <TaskPanel {...{ active, task, running, run, rows, search, refresh }} />{" "}
      <article>
        <div className="row">
          <h2>历史分析</h2>
          <div className="grow" />
          <small>最近 1,000 条 · 自动刷新</small>
          <button onClick={refresh} aria-label="刷新记录">
            <RefreshCw />
          </button>
        </div>
        {error && <p className="error">{error}</p>}
        <div className="row filters">
          <Search />
          <input
            value={q}
            placeholder="模型、会话、任务、项目或提交 ID"
            onChange={(e) => search(e.target.value)}
          />
          <select value={range} onChange={(e) => days(+e.target.value)}>
            <option value="0">全部时间</option>
            <option value="1">过去 24 小时</option>
            <option value="7">过去 7 天</option>
          </select>
        </div>
        <div className="numbers">
          <div>
            请求数<b>{rows.length}</b>
          </div>
          <div>
            已报告 Token
            <b>{fmt(sum((r) => (r.Known ? r.Input + r.Output : 0)))}</b>
          </div>
          <div>
            缓存命中 Token<b>{fmt(sum((r) => r.Cached))}</b>
          </div>
          <div>
            已计价估算<b>{priced ? money(cost) : "—"}</b>
          </div>
        </div>
        <small>
          已计价 {priced} 条 · 用量未知 {rows.filter((r) => !r.Known).length}{" "}
          条。按最终响应的用量和当时的线路单价估算，不含失败尝试的潜在费用。
        </small>
        {bars.map((b) => (
          <div className="row bar" key={b.n}>
            <span>{b.n}</span>
            <div className="grow">
              <div style={{ width: (100 * b.v) / (bars[0].v || 1) + "%" }} />
            </div>
            {fmt(b.v)}
          </div>
        ))}
      </article>
      <Diagnostics rows={rows} search={search} /> <Simulator rows={rows} />
      <RequestList hasEvents={events.length > 0} rows={rows} search={search} />
    </div>
  );
}
