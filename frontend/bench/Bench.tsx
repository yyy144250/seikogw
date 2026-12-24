import { useEffect, useState } from "react";
import { api } from "../desktop";
import { Compare, Example, patchName, taskName } from "./Compare";
import "./bench.css";
import { Patch } from "./Evidence";
import { Records, Detail } from "./Records";
import { Report } from "./report";
import { useJobs, ProgressView, Actions } from "./Jobs";
import { Create, Library, Draft } from "./Create";
export function Bench() {
  const [initial, seed] = useState<Partial<Draft>>();
  const { own, partial, active, error: warning, watch, follow } = useJobs();
  function create(id?: string) {
    seed(id ? { tasks: [id] } : undefined);
    show("新建实验");
  }
  const [tab, show] = useState("内置示例");
  const [reports, save] = useState<Report[]>([]);
  const [selected, open] = useState<Report>();

  const [examples, set] = useState<Example[]>([]);
  const [index, pick] = useState(0);
  const [error, fail] = useState("");
  useEffect(() => {
    api()
      .BenchExamples()
      .then((s) => set(JSON.parse(s)))
      .catch((e) => fail(String(e)));
  }, []);
  useEffect(() => {
    if (!follow) return;
    const report = own.find((r) => r.experiment.plan.id === follow);
    if (report && tab === "实验记录" && !selected) open(report);
  }, [own, follow]);
  const e = examples[index];
  const local = selected && !reports.includes(selected);
  return (
    <div className="bench">
      <div className="benchLine">
        <div className="sources">
          {["内置示例", "实验记录", "任务库"].map((t) => (
            <button
              key={t}
              aria-pressed={t === tab}
              onClick={() => {
                show(t);
                open(undefined);
              }}
            >
              {t}
            </button>
          ))}
        </div>
        <button
          className="primary"
          disabled={!examples.length || !!active || tab === "新建实验"}
          onClick={() => create()}
        >
          新建模拟实验
        </button>
      </div>
      {warning && (
        <small role="alert" className="miss">
          {warning}
        </small>
      )}
      {active && <ProgressView job={active} />}
      {tab === "新建实验" ? (
        <Create
          examples={examples}
          initial={initial}
          done={(r) => {
            watch(r);
            open(undefined);
            show("实验记录");
          }}
        />
      ) : tab === "任务库" ? (
        <Library examples={examples} start={create} />
      ) : tab === "实验记录" ? (
        selected ? (
          <>
            <div className="benchLine">
              <button onClick={() => open(undefined)}>‹ 返回列表</button>
              <small>
                {local ? "本机实验" : "导入报告 · 只读 · 无法认证来源"}
              </small>
            </div>
            {local && (
              <Actions
                report={selected}
                partial={partial.includes(selected.experiment.plan.id)}
                rerun={() => {
                  seed(selected.experiment.plan.config);
                  show("新建实验");
                }}
              />
            )}
            <Detail examples={examples} report={selected} />
          </>
        ) : (
          <Records
            interrupted={partial}
            running={!!active}
            own={own}
            reports={reports}
            open={open}
            add={(r) => {
              save([r, ...reports]);
              open(r);
            }}
          />
        )
      ) : (
        <>
          {error && (
            <div role="alert" className="error">
              {error}
            </div>
          )}
          <div className="benchLine">
            <h2>看看补丁修好了什么</h2>
            <small>
              用相同检查比较两份预设补丁。这里展示已知结果，没有调用真实模型。
            </small>
          </div>
          <div className="sources">
            {examples.map(({ Task: t }, i) => (
              <button
                key={t.id}
                aria-pressed={index === i}
                onClick={() => pick(i)}
              >
                {taskName(t.id)}
              </button>
            ))}
          </div>
          {e ? (
            <article className="benchPanel">
              <h2>
                {index
                  ? "写死 high 会漏掉哪些请求？"
                  : "只修正响应头大小写，能解决 502 吗？"}
              </h2>
              <Compare
                key={e.Task.id}
                diff={e.Diff}
                left={"A · " + patchName(e.Baseline)}
                right="B · 完整修复"
              />
              <Patch title="A" patch={e.Patches[e.Baseline]} />
              <Patch title="B" patch={e.Patches.fixed} />
              <small>来自已审阅补丁的预期结果 · 不计入本机实验</small>
            </article>
          ) : (
            !error && <p>正在读取内置检查…</p>
          )}
        </>
      )}
    </div>
  );
}
