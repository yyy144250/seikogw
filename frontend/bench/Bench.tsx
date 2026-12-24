import { useEffect, useState } from "react";
import { api } from "../desktop";
import { Compare, Example, patchName, taskName } from "./Compare";
import "./bench.css";
import { Patch } from "./Evidence";
import { Records, Detail } from "./Records";
import { Report } from "./report";
import { Create, Library } from "./Create";
export function Bench() {
  const [initial, seed] = useState<string>();
  const [own, remember] = useState<Report[]>([]);
  function create(id?: string) {
    seed(id);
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
  const e = examples[index];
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
          disabled={!examples.length}
          onClick={() => create()}
        >
          新建实验
        </button>
      </div>
      {tab === "新建实验" ? (
        <Create
          examples={examples}
          initial={initial ? { tasks: [initial] } : undefined}
          done={(r) => {
            remember([r, ...own]);
            open(r);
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
                {own.includes(selected)
                  ? "本机实验"
                  : "导入报告 · 仅核对内容一致性，无法认证来源"}
              </small>
            </div>
            <Detail examples={examples} report={selected} />
          </>
        ) : (
          <Records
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
            <h2>内置示例</h2>
            <small>
              同一个历史故障，两份补丁，使用相同检查。无需账号和网关。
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
