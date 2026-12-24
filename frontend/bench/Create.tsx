import { useState } from "react";
import { api } from "../desktop";
import { Example, taskName, scenario } from "./Compare";
import { Config, Plan, mode } from "./report";
export function Library({
  examples,
  start,
}: {
  examples: Example[];
  start: (id: string) => void;
}) {
  return (
    <>
      {examples.map(({ Task: t, Diff: d }) => (
        <article className="benchPanel" key={t.id}>
          <div className="benchLine">
            <h2>{taskName(t.id)}</h2>
            <button onClick={() => start(t.id)}>用此任务模拟</button>
          </div>
          <p>{t.brief}</p>
          <details className="benchFold">
            <summary>工程起点与验收范围 · {d.rows.length} 项检查</summary>
            <code>{t.base}</code>
            <p>允许修改 · {t.editable.join("、")}</p>
            <p>受保护 · {t.protected.join("、")}</p>
            <p>{t.environment}</p>
            {d.rows.map((row) => (
              <small key={row.test}>{scenario(row.test)}</small>
            ))}
          </details>
        </article>
      ))}
    </>
  );
}
export type Draft = Pick<
  Config,
  | "mode"
  | "order"
  | "parallel"
  | "repeats"
  | "tasks"
  | "requestLimit"
  | "timeoutSeconds"
>;
const fields = [
  ["repeats", "每档重复次数", 20],
  ["requestLimit", "每轮请求上限", 100],
  ["timeoutSeconds", "每轮超时（秒）", 600],
  ["parallel", "并发轮数", 4],
] as const;
export function Create({
  examples,
  initial,
  done,
}: {
  examples: Example[];
  initial?: Partial<Draft>;
  done: (r: string) => void;
}) {
  const [form, set] = useState<Draft>({
    mode: "loopback",
    order: "alternate",
    parallel: 2,
    repeats: 3,
    requestLimit: 3,
    timeoutSeconds: 90,
    tasks: examples.map((e) => e.Task.id),
    ...initial,
  });
  const [plan, preview] = useState<Plan>(),
    [repo, select] = useState(""),
    [busy, wait] = useState(""),
    [error, fail] = useState(""),
    [cli, allow] = useState(false);
  function change(p: Partial<Draft>) {
    set({ ...form, ...p });
    preview(undefined);
    allow(false);
    fail("");
  }
  async function act(label: string, action: () => Promise<void>) {
    wait(label);
    fail("");
    try {
      await action();
    } catch (e) {
      fail(String(e));
      preview(undefined);
    } finally {
      wait("");
    }
  }
  const real = form.mode === "codex-loopback";
  return (
    <article className="benchPanel">
      <h2>用预设补丁模拟工程验收</h2>
      <p>
        用 Medium 和 High
        标记两组请求，检查参数传递和补丁验收。不会让真实模型写代码，结果不能用来选档位。
      </p>
      <small>
        各档使用相同的历史代码和检查。实验使用预设补丁，仅验证配置传递和验收流程。
      </small>
      <fieldset disabled={!!busy}>
        <div className="benchLine">
          {examples.map(({ Task: t }) => (
            <label key={t.id}>
              <input
                type="checkbox"
                checked={form.tasks.includes(t.id)}
                onChange={(e) =>
                  change({
                    tasks: e.target.checked
                      ? [...form.tasks, t.id]
                      : form.tasks.filter((id) => id !== t.id),
                  })
                }
              />
              {taskName(t.id)}
            </label>
          ))}
        </div>
        <div className="benchFields">
          <label>
            执行模式
            <select
              value={form.mode}
              onChange={(e) => change({ mode: e.target.value })}
            >
              {Object.entries(mode).map(([k, v]) => (
                <option key={k} value={k}>
                  {v}
                </option>
              ))}
            </select>
          </label>
          <label>
            配对顺序
            <select
              value={form.order}
              onChange={(e) => change({ order: e.target.value })}
            >
              <option value="alternate">交错顺序</option>
              <option value="fixed">固定顺序</option>
            </select>
          </label>
          {fields.map(([key, title, max]) => (
            <label key={key}>
              {title}
              <input
                type="number"
                min="1"
                max={max}
                value={form[key] || ""}
                onChange={(e) => change({ [key]: Number(e.target.value) })}
              />
            </label>
          ))}
        </div>
        <div className="benchLine">
          <button
            onClick={() =>
              act("选择仓库", async () => {
                const v = await api().BenchChooseRepo();
                if (v) {
                  select(v);
                  change({});
                }
              })
            }
          >
            {repo ? "已选择 · " + repo : "选择 SeikoGW 仓库"}
          </button>
          <button
            disabled={!form.tasks.length}
            onClick={() =>
              act("正在核对计划", async () =>
                preview(
                  JSON.parse(await api().BenchPlan(JSON.stringify(form))),
                ),
              )
            }
          >
            预览计划
          </button>
        </div>
        <small>
          请选择包含历史提交的可信仓库。需要 Git、Go 1.26+
          和已缓存依赖，不会自动下载。临时目录不提供系统隔离。
        </small>
        {plan && (
          <div className="benchPreview">
            <b>
              {mode[form.mode]} · {form.tasks.length} 道任务 ·{" "}
              {plan.trials.length} 轮 · 最多{" "}
              {form.mode === "mock" ? 0 : plan.requestBudget} 次客户端请求
            </b>
            <small>
              {plan.config.agent} {plan.config.agentVersion} ·{" "}
              {plan.config.model} · {plan.config.route} ·{" "}
              {real ? "启动真实 CLI" : "不启动真实 CLI"} ·
              无真实模型费用。会在本机编译并运行已审阅样例。
              {form.mode === "synthetic" &&
                "人为交替替换补丁，验证修复与回归展示。"}
            </small>
            {real && (
              <label>
                <input
                  type="checkbox"
                  checked={cli}
                  onChange={(e) => allow(e.target.checked)}
                />
                允许本轮使用临时 HOME、只读 Codex 与本机模拟上游
              </label>
            )}
            <button
              className="primary"
              disabled={!repo || (real && !cli)}
              onClick={() =>
                act("正在检查环境并执行实验…", async () =>
                  done(await api().BenchStart(plan.id, cli)),
                )
              }
            >
              检查环境并开始
            </button>
          </div>
        )}
      </fieldset>
      {busy && <small role="status">{busy}</small>}
      {error && (
        <div role="alert" className="error">
          {error}
        </div>
      )}
    </article>
  );
}
