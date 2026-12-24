import { useEffect, useState } from "react";
import { api } from "../desktop";
import { Report, Result, status } from "./report";
import { taskName } from "./Compare";
type Progress = {
  ID: string;
  Total: number;
  Finished: number;
  Failed: number;
  Waiting: number;
  Stopping: boolean;
  Active: Result[] | null;
};
type History = {
  Active: Progress | null;
  Items: Report[] | null;
  Interrupted: string[] | null;
  Warning: string;
};
export function useJobs() {
  const [own, save] = useState<Report[]>([]),
    [partial, mark] = useState<string[]>([]),
    [active, set] = useState<Progress | null>(null),
    [error, fail] = useState(""),
    [follow, watch] = useState("");
  useEffect(() => {
    let ended = false,
      timer: number;
    async function poll(full: boolean) {
      try {
        const h: History = JSON.parse(await api().BenchHistory(full));
        if (ended) return;
        if (!h.Active && !full) {
          void poll(true);
          return;
        }
        set(h.Active);
        fail(h.Warning);
        if (full) {
          save(h.Items ?? []);
          mark(h.Interrupted ?? []);
        }
        if (h.Active) timer = window.setTimeout(() => void poll(false), 600);
      } catch (e) {
        if (!ended) {
          fail(String(e));
          timer = window.setTimeout(() => void poll(true), 3000);
        }
      }
    }
    void poll(true);
    return () => {
      ended = true;
      clearTimeout(timer);
    };
  }, [follow]);
  return { own, partial, active, error, watch, follow };
}

export function ProgressView({ job }: { job: Progress }) {
  const [error, fail] = useState("");
  return (
    <article className="benchPanel">
      <div className="benchLine">
        <h2 role="status">
          {job.Stopping ? "正在取消" : "实验进行中"} · 已结束 {job.Finished}/
          {job.Total} 轮
        </h2>
        <button
          disabled={job.Stopping}
          onClick={() =>
            api()
              .BenchCancel(job.ID)
              .catch((e) => fail(String(e)))
          }
        >
          取消实验
        </button>
      </div>
      <progress
        style={{ width: "100%" }}
        aria-label="实验进度"
        value={job.Finished}
        max={job.Total}
      />
      <small>
        失败或超时 {job.Failed} · 等待 {job.Waiting} · 离开页面后继续在本机运行
      </small>
      {job.Active?.map((r) => (
        <b key={r.trial.id}>
          {taskName(r.trial.task)} · {r.trial.effort} · 第 {r.trial.repeat} 次 ·{" "}
          {status[r.state]}
        </b>
      ))}
      {error && <small role="alert">{error}</small>}
    </article>
  );
}
export function Actions({
  report,
  partial,
  rerun,
}: {
  report: Report;
  partial: boolean;
  rerun: () => void;
}) {
  const [msg, set] = useState("");
  return (
    <div className="benchLine">
      {partial ? (
        <b className="miss">实验中断 · 仅保留已写入的证据</b>
      ) : (
        <button
          onClick={() =>
            api()
              .BenchExport(report.experiment.plan.id)
              .then((ok) => set(ok ? "已导出 JSON" : ""))
              .catch((e) => set(String(e)))
          }
        >
          导出 JSON
        </button>
      )}
      <small role="status">{msg}</small>
      <button onClick={rerun}>按相同配置新建</button>
    </div>
  );
}
