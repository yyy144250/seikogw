import type { Call } from "./history";
const fmt = (n: number) => n.toLocaleString();
export function Diagnostics({
  rows,
  search,
}: {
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
  return (
    <>
      {" "}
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
      {latest?.Path !== "local" && (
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
      )}
    </>
  );
}
