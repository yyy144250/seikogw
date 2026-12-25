// Reports.tsx：按会话或项目分组展示用量，并给出可核对的诊断提示。
import { projectKey } from "./projectIdentity";
import { SessionLink } from "./SessionLink";
import { SessionCard } from "./SessionCard";
import type { Call } from "./history";
type Jump = (key: string) => void;
export function Groups({
  rows,
  project = false,
  pageOnly = false,
  open,
  chart,
}: {
  rows: Call[];
  project?: boolean;
  pageOnly?: boolean;
  open: Jump;
  chart: Jump;
}) {
  const groups = new Map<string, Call[]>();
  for (const r of rows) {
    const key = project ? projectKey(r) : r.Session;
    if (!key) continue;
    if (!groups.has(key)) groups.set(key, []);
    groups.get(key)!.push(r);
  }
  return (
    <article>
      <h2>
        {project ? "项目成本报告" : pageOnly ? "会话 · 本页筛选" : "会话"} ·{" "}
        {groups.size}
      </h2>
      <p>
        {project
          ? "按本机项目标识汇总当前筛选的请求。同名项目分别计量。旧版仅有目录名的记录请先在任务中重新关联。"
          : groups.size === 0
            ? "当前筛选没有可归组的会话。"
            : rows[0]?.Path === "local"
              ? "总量为输入加输出。缓存和推理已包含在其中，缺失的子项按 0 展示。"
              : "仅汇总本页筛选结果。查看完整会话可跨页核对同一设备和入口的全部关联请求。"}
      </p>
      {[...groups].map(([key, calls]) => {
        if (!project && calls[0].Path === "local")
          return (
            <SessionCard
              key={key}
              calls={calls}
              open={() => open(key)}
              chart={() => chart(key)}
            />
          );
        const known = calls.filter(
          (r) =>
            r.Known &&
            r.Priced &&
            !r.RelayOnly &&
            r.Provider !== -2 &&
            r.SourceKind !== "subscription",
        );
        const expensive = known.slice().sort((a, b) => b.Cost - a.Cost)[0];
        return (
          <div className="key row" key={key}>
            <div className="grow">
              <b>{project ? key : "会话 " + key.slice(0, 12)}</b>
              <small>
                {new Date(calls[0].At).toLocaleString()} · {calls.length} 条 ·{" "}
                {calls
                  .reduce((n, r) => n + (r.Known ? r.Input + r.Output : 0), 0)
                  .toLocaleString()}{" "}
                已报告 Token
              </small>
              {expensive && (
                <small>
                  已计价 {known.length}/{calls.length} · 合计 $
                  {known.reduce((n, r) => n + r.Cost, 0).toFixed(6)} · 最高{" "}
                  {expensive.Upstream || expensive.Model} $
                  {expensive.Cost.toFixed(6)}
                </small>
              )}
              {!expensive && <small>费用未知</small>}
            </div>
            {!project && <SessionLink id={calls[0].ID} label="查看完整会话" />}
            <button onClick={() => chart(key)}>上下文</button>
            <button onClick={() => open(key)}>明细</button>
          </div>
        );
      })}
    </article>
  );
}
export function Advice({ rows, open }: { rows: Call[]; open: Jump }) {
  const priced = rows.filter((r) => r.Priced).sort((a, b) => b.Cost - a.Cost);
  const growth = rows
    .filter((r) => r.Growth > 0)
    .sort((a, b) => b.Growth - a.Growth)[0];
  const repeated = rows
    .filter((r) => r.Repeats > 0)
    .sort((a, b) => b.RepeatedBytes - a.RepeatedBytes)[0];
  const suggestions: [Call | undefined, string][] = [
    [
      priced[0],
      `最高单次估算 $${priced[0]?.Cost.toFixed(6)}，优先核对模型和输入规模。`,
    ],
    [
      growth,
      `输入增加 ${growth?.Growth.toLocaleString()} Token，检查是否携带过长历史或工具结果。`,
    ],
    [
      repeated,
      `疑似重复工具结果 ${repeated?.RepeatedBytes.toLocaleString()} 字节，确认文件是否变化后再考虑复用。`,
    ],
  ];
  return (
    <article>
      <h2>成本诊断</h2>
      {!suggestions.some(([r]) => r) && (
        <p>当前没有已计价记录或可定位的增长、重复信号。</p>
      )}
      {suggestions.map(
        ([r, msg], i) =>
          r && (
            <div key={i} className="row key">
              <span className="grow">{msg}</span>
              <button onClick={() => open(r.ID)}>查看记录</button>
            </div>
          ),
      )}
    </article>
  );
}
