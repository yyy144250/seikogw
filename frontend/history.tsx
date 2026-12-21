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
  const [limit, cap] = useState(""),
    [usd, budget] = useState("");
  const [name, setName] = useState("");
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
  const series = rows
    .filter((r) => r.Known)
    .slice(0, 36)
    .reverse();
  const peak = Math.max(1, ...series.map((r) => r.Input));
  const inputs = sum((r) => (r.Known ? r.Input : 0));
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
      <article>
        <h2>编程任务</h2>
        <p>
          开始后，所有通过此桌面网关的新请求都归入当前任务，直到手动结束。并行工作请按会话筛选。
        </p>
        <div className="row">
          {active ? (
            <b className="grow">{active}</b>
          ) : (
            <input
              placeholder="例如：重构登录模块"
              value={name}
              onChange={(e) => setName(e.target.value)}
            />
          )}
          <button
            className="primary"
            disabled={!running || (!active && !name.trim())}
            onClick={() =>
              run(async () => {
                await window.go.main.Desktop.Task(
                  active ? "" : name,
                  +limit,
                  +usd,
                );
                setName("");
                await refresh();
              })
            }
          >
            {!running ? "请先启动网关" : active ? "结束任务" : "开始任务"}
          </button>
        </div>
        {!active ? (
          <>
            <div className="row filters">
              <span>最多请求</span>
              <input
                type="number"
                min="0"
                value={limit}
                onChange={(e) => cap(e.target.value)}
                placeholder="不限"
              />
              <span>费用阈值 $</span>
              <input
                type="number"
                value={usd}
                min="0"
                step="any"
                onChange={(e) => budget(e.target.value)}
                placeholder="不限"
              />
            </div>
            <small>
              0
              表示不限。费用阈值仅适用于已配置输入和输出单价的别名线路，按次结算，单次可能超出。启用后拒绝并发，缺失用量或发生重试时暂停后续请求。
            </small>
          </>
        ) : (
          task && (
            <p>
              已受理 {task.Used} / {task.Limit || "不限"} 次 · 已计价{" "}
              {money(task.Spent)} {task.USD > 0 ? " / $" + task.USD : ""}{" "}
              {task.Uncertain
                ? "· 费用不确定，已暂停"
                : (task.USD > 0 && task.Spent >= task.USD) ||
                    (task.Limit > 0 && task.Used >= task.Limit)
                  ? "· 已达阈值"
                  : ""}
            </p>
          )
        )}
        {[...new Set(rows.map((r) => r.Task.ID).filter(Boolean))]
          .slice(0, 12)
          .map((id) => {
            const calls = rows.filter((r) => r.Task.ID === id);
            return (
              <div className="row key" key={id}>
                <div className="grow">
                  <b>{calls[0].Task.Name}</b>
                  {calls[0].Project && (
                    <small title={calls[0].Revision}>
                      {calls[0].Project} · {calls[0].Revision.slice(0, 9)}
                    </small>
                  )}
                </div>
                {calls.length} 次 ·{" "}
                {fmt(calls.reduce((n, c) => n + c.Input + c.Output, 0))} tok ·{" "}
                {calls.some((c) => c.Priced)
                  ? money(calls.reduce((n, c) => n + c.Cost, 0))
                  : "未计价"}
                <button
                  title="选择 Git 仓库根目录，将当前 HEAD 关联到此任务"
                  onClick={() =>
                    run(async () => {
                      await window.go.main.Desktop.Project(
                        id,
                        !!calls[0].Revision,
                      );
                      await refresh();
                    })
                  }
                >
                  {calls[0].Revision ? "解除关联" : "关联 Git"}
                </button>
                <button onClick={() => search(id)}>查看明细</button>
              </div>
            );
          })}
      </article>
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
      <article>
        <h2>输入与缓存</h2>
        <p>
          最近 {series.length}{" "}
          次已报告请求，从左到右按时间排列。蓝色为输入中未标记缓存的部分，绿色为已报告缓存命中。
        </p>
        <div className="trend">
          {series.map((r) => (
            <button
              title={
                new Date(r.At).toLocaleString() +
                " · " +
                r.Input +
                " 输入 / " +
                r.Cached +
                " 缓存"
              }
              key={r.ID}
              onClick={() => search(r.ID)}
              style={{ height: Math.max(2, (100 * r.Input) / peak) + "%" }}
            >
              <i style={{ height: (100 * r.Cached) / (r.Input || 1) + "%" }} />
            </button>
          ))}
        </div>
        <small>
          已报告缓存占比{" "}
          {inputs
            ? ((100 * sum((r) => r.Cached)) / inputs).toFixed(1) + "%"
            : "—"}{" "}
          · 同会话相邻输入最大增长{" "}
          {fmt(Math.max(0, ...rows.map((r) => r.Growth)))}{" "}
          Token。未上报缓存时占比可能偏低。
        </small>
      </article>
      <article>
        <h2>工具诊断</h2>
        {rows.some((r) => r.Alert) && (
          <div className="error">
            <b>建议检查 · {rows.filter((r) => r.Alert).length} 条异常信号</b>
            {rows
              .filter((r) => r.Alert)
              .slice(0, 4)
              .map((r) => (
                <div className="row key" key={r.ID}>
                  <span className="grow">{r.Alert}</span>
                  <button
                    onClick={() => search(r.Session || r.Task.ID || r.ID)}
                  >
                    定位上下文
                  </button>
                </div>
              ))}
            <small>
              可能是正常轮询，不自动中断。请核对工具输入与环境是否有变化。
            </small>
          </div>
        )}
        <div className="numbers">
          <div>
            首次可见结果<b>{sum((r) => r.NewTools)}</b>
          </div>
          <div>
            历史重复携带<b>{sum((r) => r.Carried)}</b>
          </div>
          <div>
            疑似重复执行<b>{sum((r) => r.Repeats)}</b>
          </div>
          <div>
            重复结果体积<b>{fmt(sum((r) => r.RepeatedBytes))} B</b>
          </div>
        </div>
        <small>
          同一任务与会话内，仅当调用编号变化、工具参数和结果相同才提示重复。体积按
          JSON 字节数统计，仅分析每次请求最后 128 条可见结果。
        </small>
      </article>
      <Simulator rows={rows} />
      <article>
        <h2>请求记录</h2>
        {!rows.length && (
          <p>
            {events.length
              ? "没有匹配的记录"
              : "通过网关发送一次请求后，这里会显示真实记录。不会保存提示词和模型回复。"}
          </p>
        )}
        {rows.slice(0, 100).map((r) => (
          <details key={r.ID}>
            <summary>
              <time>{new Date(r.At).toLocaleString()}</time>
              <b>{r.Model}</b>
              <span className={r.Status >= 400 ? "bad" : "ok"}>{r.Status}</span>
              　{r.Known ? fmt(r.Input + r.Output) + " tok" : "未知"}　
              {r.DurationMS.toFixed(0)} ms
            </summary>
            <p>
              {r.Path} · 上游 #{r.Provider} {r.Upstream} · 尝试 {r.Attempts} 次
              · 首段 {r.FirstMS ? r.FirstMS.toFixed(1) + " ms" : "—"}
            </p>
            <p>
              {r.Known
                ? "输入 " +
                  r.Input +
                  "（缓存 " +
                  r.Cached +
                  "） · 输出 " +
                  r.Output +
                  "（推理 " +
                  r.Reasoning +
                  "）"
                : "用量未知"}{" "}
              ·{" "}
              {r.Priced
                ? money(r.Cost) +
                  "　单价 " +
                  [r.Price.Input, r.Price.Cache, r.Price.Output].join(" / ")
                : "未计价"}
            </p>
            {!!r.Tools?.length && (
              <p>
                上下文中的工具结果 {r.Tools.length} 条 ·{" "}
                {r.Tools.map((t) => t.Name + " (" + t.Bytes + " B)").join("，")}
              </p>
            )}
            {r.Growth !== 0 && (
              <p>
                相对上次输入 {r.Growth > 0 ? "+" : ""}
                {fmt(r.Growth)} Token
              </p>
            )}
            {r.Repeats > 0 && (
              <p>疑似重复执行 {r.Repeats} 次，检查是否反复读取未变化的内容。</p>
            )}
            <small>{r.ID}</small>
            {r.Session && (
              <button onClick={() => search(r.Session)}>
                查看同一会话 · {r.Session.slice(0, 8)}
              </button>
            )}
          </details>
        ))}
        {rows.length > 100 && <p>明细展示前 100 条，使用筛选查看其余记录。</p>}
      </article>
    </div>
  );
}
