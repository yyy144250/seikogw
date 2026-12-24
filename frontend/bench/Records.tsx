import { Evidence } from "./Evidence";
import { Example } from "./Compare";
import { useRef, useState } from "react";
import { api } from "../desktop";
import { taskName } from "./Compare";
import { Report, started, mode, status, duration, reason } from "./report";
export function Records({
  interrupted,
  running,
  own,
  reports,
  open,
  add,
}: {
  interrupted: string[];
  running: boolean;
  own: Report[];
  reports: Report[];
  open: (r: Report) => void;
  add: (r: Report) => void;
}) {
  const input = useRef<HTMLInputElement>(null);
  const [error, set] = useState(""),
    [busy, wait] = useState(false);
  async function read(file: File) {
    wait(true);
    set("");
    try {
      if (file.size > 4 * 1024 * 1024)
        throw Error("请选择 4 MiB 以内的 JSON 报告");
      const r = JSON.parse(await api().BenchImport(await file.text()));
      add(r);
    } catch (e) {
      set(String(e));
    } finally {
      wait(false);
    }
  }
  return (
    <>
      <div className="benchLine">
        <small>导入的报告仅在本页保留，不会执行任何代码。</small>
        <input
          ref={input}
          type="file"
          hidden
          accept=".json"
          onChange={(e) => {
            const f = e.target.files?.[0];
            e.target.value = "";
            if (f) void read(f);
          }}
        />
        <button disabled={busy} onClick={() => input.current?.click()}>
          {busy ? "正在核对…" : "导入 JSON 报告"}
        </button>
      </div>
      {error && (
        <div className="error" role="alert">
          {error}
        </div>
      )}
      {!running && !own.length && !reports.length && (
        <article>
          暂无实验记录。可以先看「内置示例」，或导入 SeikoBench 实验报告。
        </article>
      )}
      {[...own, ...reports].map((r, i) => {
        const s = r.summary,
          c = r.experiment.plan.config;
        return (
          <button className="benchRecord" key={i} onClick={() => open(r)}>
            <div>
              <b>
                {own.includes(r)
                  ? interrupted.includes(r.experiment.plan.id)
                    ? "中断"
                    : "本机"
                  : "导入"}{" "}
                ·{" "}
                {s.Canceled ? "已取消" : s.Unstarted ? "未全部执行" : "已结束"}{" "}
                · {mode[c.mode]}
              </b>
              <small>
                {started(r)} · {c.tasks.length} 道任务 · Medium / High
              </small>
            </div>
            <div>
              {s.Passed} 通过 · {s.Failed} 失败
              <small>
                已执行 {s.Executed}/{s.Planned} · 工程可比{" "}
                {s.EngineeringComparable} 轮 ›
              </small>
            </div>
          </button>
        );
      })}
    </>
  );
}
export function Detail({
  report: r,
  examples,
}: {
  report: Report;
  examples: Example[];
}) {
  const { experiment: e, summary: s } = r,
    c = e.plan.config;
  return (
    <>
      <article className="benchPanel">
        <div className="benchLine">
          <h2>
            {s.Canceled > 0 ? "已取消 · " : s.Unstarted ? "未完成 · " : ""}
            {mode[c.mode]} · {s.Passed} 轮通过，{s.Failed} 轮行为失败
          </h2>
          <small>总耗时 {duration(e.elapsedNs)}</small>
        </div>
        <p>
          已执行 {s.Executed}/{s.Planned} 轮 ·{" "}
          {c.tasks.map(taskName).join("、")}
        </p>
        <small>
          未调用真实模型。
          {c.mode === "synthetic"
            ? "补丁差异由示例预设。"
            : "两组使用预设补丁。"}
          结果反映补丁通过了哪些检查，无法判断哪种推理档位编程更强。
        </small>
        {s.Unverified +
          s.Canceled +
          s.Unstarted +
          s.Timeout +
          s.BuildFailed +
          s.Infrastructure +
          s.Environment +
          s.Review >
          0 && (
          <small className="miss">
            部分轮次没有有效行为结论，请展开实验条件或查看逐轮记录。
          </small>
        )}
        {s.Warnings?.map((w) => (
          <b key={w} className="miss">
            {reason(w)}
          </b>
        ))}
        <details className="benchFold">
          <summary>
            实验条件与计量 · {c.tasks.length} 道任务 · Medium / High
          </summary>
          <p>
            工程可比 {s.EngineeringComparable} 轮 ·{" "}
            {e.identity
              ? "独立执行 " + s.Independent + " 次"
              : "独立执行次数未知"}
          </p>
          <p>
            {started(r)} · {c.agent} {c.agentVersion} · {c.model} · {c.route}
          </p>
          <p>
            各重复 {c.repeats} 次 · {c.order === "alternate" ? "交错" : "固定"}
            顺序 · 并发 {c.parallel} · 每轮 {c.timeoutSeconds} 秒 / 最多{" "}
            {c.requestLimit} 次请求
          </p>
          <p>
            请求 {s.Requests} · 上游尝试 {s.Attempts} · 模拟上报 Token{" "}
            {s.ReportedTokens ?? "未知"} · 缺失 {s.MissingUsage} 次 · 排除{" "}
            {s.ExcludedTraces} 轮异常追踪 · 费用未知
          </p>
          <p>
            环境异常 {s.Environment} · 基础设施异常 {s.Infrastructure} ·
            构建失败 {s.BuildFailed} · 取消 {s.Canceled} · 超时 {s.Timeout} ·
            待审 {s.Review} · 未核实 {s.Unverified} · 未执行 {s.Unstarted}
          </p>
          {s.Groups.map((g) => (
            <p key={g.Task + g.Effort}>
              {taskName(g.Task)} · {g.Effort} · 通过 {g.Passed}/{g.Planned} ·
              首轮{status[g.First]}
            </p>
          ))}
          <code>{e.plan.id}</code>
        </details>
      </article>
      <Evidence report={r} examples={examples} />
      <h2>逐轮记录</h2>
      <article className="benchPanel">
        {e.results.map(({ trial: t, state, generation: g, evaluation: v }) => (
          <div className="benchLine" key={t.id}>
            <div>
              <b>
                {taskName(t.task)} · 第 {t.repeat} 次 · {t.effort}
              </b>
              <small>
                生成 {duration(g.elapsedNs)} · 验收 {duration(v?.elapsedNs)}
              </small>
            </div>
            <span>
              {state === "planned"
                ? "未执行"
                : reason(s.Issues[t.id] ?? v?.status ?? state)}
            </span>
          </div>
        ))}
      </article>
    </>
  );
}
