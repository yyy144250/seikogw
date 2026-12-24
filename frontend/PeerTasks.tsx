import { useState, useEffect } from "react";
import { api, type State } from "./desktop";
import { processStatus } from "./runBudget";
export type Brief = Pick<
  State["Runs"][number],
  "Client" | "Process" | "Started"
> & { ID: string; Name: string; Limit: number; Used: number; Tokens: number };
export function PeerTasks() {
  const [list, set] = useState<
    { id: string; name: string; rows?: Brief[]; error?: string }[]
  >([]);
  useEffect(() => {
    let live = true,
      timer: number;
    async function refresh() {
      try {
        const v = await api().Devices();
        const entries = await Promise.all(
          Object.keys(v.Sources)
            .filter((id) => v.Tasks[id])
            .map(async (id) => {
              const name = v.Names[id] || v.Sources[id];
              try {
                return { id, name, rows: await api().PeerTasks(id) };
              } catch (e) {
                return { id, name, error: String(e) };
              }
            }),
        );
        if (live) set(entries);
      } catch {
        if (live) set([]);
      } finally {
        if (live) timer = window.setTimeout(refresh, 15000);
      }
    }
    refresh();
    return () => {
      live = false;
      clearTimeout(timer);
    };
  }, []);
  return (
    <>
      {list.map((v) => (
        <article className="runPanel" key={v.id}>
          <h2>{v.name} · 远端任务（只读）</h2>
          {v.error ? (
            <small role="alert">{v.error}</small>
          ) : !v.rows?.length ? (
            <small>暂无进行中的任务</small>
          ) : (
            v.rows.map((r) => (
              <div className="row runNumbers" key={r.ID}>
                <b className="grow">
                  {r.Name} · {r.Client}
                </b>
                <span>{processStatus(r.Process)}</span>
                <span>
                  已受理 {r.Used} / {r.Limit || "不限"} 次
                </span>
                <span>{r.Tokens.toLocaleString()} Token</span>
              </div>
            ))
          )}
        </article>
      ))}
    </>
  );
}
