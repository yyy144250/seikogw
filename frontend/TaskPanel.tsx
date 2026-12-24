import { projectSource } from "./projectIdentity";
import { TaskReview } from "./ActivityPanel";
import { taskReport } from "./sessionCosts";
import { useState } from "react";
import type { Call } from "./history";
const money = (v: number) => "$" + v.toFixed(6);
const fmt = (n: number) => n.toLocaleString();
export function TaskPanel({
  rows,
  search,
  refresh,
  active,
  task,
  running,
  run,
}: {
  rows: Call[];
  search: (q: string) => void;
  refresh: () => Promise<void>;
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
  return (
    <article>
      <h2>共享入口计量</h2>
      <p>
        开始后归集未使用任务专属启动命令的请求。要分开统计多个终端，请从侧边栏「任务中心」创建独立入口。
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
            表示不限。费用阈值依赖可用单价和上游报告，按次结算，单次可能超出。启用后拒绝并发，缺失用量或发生重试时暂停后续请求。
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
      {[...new Set(rows.map((r) => r.Task.ID).filter(Boolean))].map((id) => {
        const calls = rows.filter((r) => r.Task.ID === id);
        const linked =
          calls[0].ProjectSource === "task" ||
          calls[0].ProjectSource === "legacy";
        const changeProject = (unlink: boolean) =>
          run(async () => {
            await window.go.main.Desktop.Project(id, unlink);
            await refresh();
          });
        return (
          <div className="row key" key={id}>
            <div className="grow">
              <b>{calls[0].Task.Name}</b>
              <details>
                <summary>当前筛选内的费用与节省报告</summary>
                <p style={{ whiteSpace: "pre-line" }}>{taskReport(calls)}</p>
                <button
                  onClick={() =>
                    run(
                      () => window.runtime.ClipboardSetText(taskReport(calls)),
                      "报告已复制",
                    )
                  }
                >
                  复制报告
                </button>
              </details>
              {linked && (
                <small title={calls[0].Revision}>
                  {calls[0].Project} · {projectSource(calls[0])}
                  {calls[0].Revision && " · " + calls[0].Revision.slice(0, 9)}
                </small>
              )}
            </div>
            {calls.length} 次 ·{" "}
            {fmt(calls.reduce((n, c) => n + c.Input + c.Output, 0))} tok ·{" "}
            {calls.some((c) => c.Priced)
              ? money(calls.reduce((n, c) => n + c.Cost, 0))
              : "未计价"}
            <button
              title="选择项目目录，手动关联此任务的全部请求，优先于专属终端"
              onClick={() => changeProject(false)}
            >
              {linked ? "重新关联项目" : "关联项目"}
            </button>
            {linked && (
              <button onClick={() => changeProject(true)}>解除关联</button>
            )}
            <TaskReview task={calls[0].Task} />
            <button onClick={() => search(id)}>筛选明细</button>
          </div>
        );
      })}
    </article>
  );
}
