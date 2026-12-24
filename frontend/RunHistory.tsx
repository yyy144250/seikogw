import { TaskReview } from "./ActivityPanel";
import { useState, useEffect } from "react";
import { History } from "lucide-react";
import { api, type State } from "./desktop";
import { Disclosure } from "./Disclosure";
import { processStatus } from "./runBudget";
export type ClosedRun = Pick<
  State["Runs"][number],
  "Task" | "Client" | "Model" | "Usage" | "Process" | "Started"
> & { Closed: number };
export function RunHistory({ providers }: { providers?: State["Providers"] }) {
  const [rows, set] = useState<ClosedRun[]>([]),
    [error, fail] = useState(false);
  useEffect(() => {
    let live = true;
    api()
      .RunHistory()
      .then((v) => {
        if (live) set(v || []);
      })
      .catch(() => {
        if (live) fail(true);
      });
    return () => {
      live = false;
    };
  }, []);
  if (!rows.length && !error) return null;
  return (
    <Disclosure
      icon={History}
      title="已结束的任务入口"
      meta={String(rows.length)}
    >
      <small>
        {error
          ? "历史读取失败"
          : "仅保留最近 100 个入口的关闭快照。终端可能仍在运行，复盘可查看之后写入的请求。"}
      </small>
      {rows.map((r) => (
        <div key={r.Task.ID} className="row runNumbers">
          <div className="grow">
            <b>
              {r.Task.Name} · {r.Task.ID.slice(0, 8)}
            </b>
            <small>
              {r.Client} · {r.Model} · {new Date(r.Closed).toLocaleString()}
            </small>
          </div>
          <span>{processStatus(r.Process)}</span>
          <TaskReview
            task={r.Task}
            entry={{ ...r, Used: r.Task.Used }}
            providers={providers}
          />
          <span>已受理 {r.Task.Used} 次</span>
          <span>{(r.Usage.Input + r.Usage.Output).toLocaleString()} Token</span>
        </div>
      ))}
    </Disclosure>
  );
}
