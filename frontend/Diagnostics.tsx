import { ContextDiff } from "./ContextDiff";
import { waste } from "./waste";
import { toolStats } from "./toolStats";
import type { Call } from "./history";
const fmt = (n: number) => n.toLocaleString();
export function Diagnostics({
  rows,
  search,
  gateway,
}: {
  gateway: boolean;
  rows: Call[];
  search: (q: string) => void;
}) {
  const sum = (f: (c: Call) => number) => rows.reduce((n, r) => n + f(r), 0);
  const series = rows
    .filter((r) => r.Known)
    .slice(0, 36)
    .reverse();
  const peak = Math.max(1, ...series.map((r) => r.Input));
  const inputs = sum((r) => (r.Known ? r.Input : 0));
  const latest = series.at(-1);
  const candidates = waste(rows);
  const tools = toolStats(rows);
  return (
    <>
      {gateway && <ContextDiff rows={rows} />}
      {!!candidates.length && (
        <article>
          <h2>优先排查 · 上下文增长</h2>
          <p>
            按重复工具结果字节数、输入增量排序，最多显示 5 条。输入增长达到
            4,096 Token 或出现重复结果时提示，请结合任务判断是否必要。
          </p>
          {candidates.map((r) => (
            <div className="row key" key={r.ID}>
              <b className="grow">{r.Upstream || r.Model}</b>
              <span>重复 {fmt(r.RepeatedBytes)} 字节</span>
              <span>输入变化 {fmt(r.Growth)} Token</span>
              <button onClick={() => search(r.ID)}>查看请求</button>
            </div>
          ))}
        </article>
      )}
      <article>
        <h2>输入与缓存</h2>
        {latest && (
          <div className="numbers">
            <div>
              最近输入<b>{fmt(latest.Input)}</b>
            </div>
            <div>
              图中峰值<b>{fmt(Math.max(...series.map((r) => r.Input)))}</b>
            </div>
            <div>
              最近缓存<b>{fmt(latest.Cached)}</b>
            </div>
            <div>
              最近输出<b>{fmt(latest.Output)}</b>
            </div>
          </div>
        )}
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
      {rows.length > 0 && rows[0].Path !== "local" && (
        <article>
          <h2>工具诊断</h2>
          {tools.length > 0 && (
            <div className="toolRank">
              <small>
                按结果与历史携带的总字节数排序。模型提出调用不代表已执行，字节数也不等于
                Token。
              </small>
              {tools.slice(0, 10).map((t) => (
                <div className="row key" key={t.name}>
                  <div className="grow">
                    <b>{t.name}</b>
                    <small>
                      {t.requests} 次请求调用 · {t.results} 个唯一结果 ·{" "}
                      {fmt(t.bytes)} B · 再次携带 {fmt(t.carried)} B
                    </small>
                    <div className="toolBar">
                      <i
                        style={{
                          width:
                            (100 * t.bytes) /
                              Math.max(1, tools[0].bytes + tools[0].carried) +
                            "%",
                        }}
                      />
                      <i
                        style={{
                          width:
                            (100 * t.carried) /
                              Math.max(1, tools[0].bytes + tools[0].carried) +
                            "%",
                        }}
                      />
                    </div>
                  </div>
                  <button onClick={() => search(t.example)}>
                    {t.peak ? "查看最大结果所在请求" : "查看调用请求"}
                  </button>
                </div>
              ))}
            </div>
          )}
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
      )}
    </>
  );
}
