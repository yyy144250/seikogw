import { useEffect, useState } from "react";
import { api } from "../desktop";
import { Example, taskName } from "./Compare";
import "./bench.css";
import { ExamplePanel } from "./ExamplePanel";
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
  const [task, pick] = useState("stream-stop");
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
  const e = examples.find((item) => item.Task.id === task) ?? examples[0];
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
            <h2>同一个历史故障，两种修法</h2>
            <small>
              教学示例可在本机复验。新建模拟实验可另测客户端和网关，支持真实
              Codex CLI 连接模拟上游。
            </small>
          </div>
          <div className="sources">
            {examples.map(({ Task: t }) => (
              <button
                key={t.id}
                aria-pressed={t.id === e?.Task.id}
                onClick={() => pick(t.id)}
              >
                {taskName(t.id)}
              </button>
            ))}
          </div>
          {e ? (
            <ExamplePanel key={e.Task.id} example={e} disabled={!!active} />
          ) : (
            !error && <p>正在读取内置检查…</p>
          )}
        </>
      )}
    </div>
  );
}
