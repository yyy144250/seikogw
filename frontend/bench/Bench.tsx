import { useEffect, useState } from "react";
import { api } from "../desktop";
import { Compare, Example, patchName, taskName } from "./Compare";
import "./bench.css";
export function Bench() {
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
      {error && (
        <div role="alert" className="error">
          {error}
        </div>
      )}
      <div className="benchLine">
        <h2>内置示例</h2>
        <small>同一个历史故障，两份补丁，使用相同检查。无需账号和网关。</small>
      </div>
      <div className="sources">
        {examples.map(({ Task: t }, i) => (
          <button key={t.id} aria-pressed={index === i} onClick={() => pick(i)}>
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
          <small>来自已审阅补丁的预期结果 · 不计入本机实验</small>
        </article>
      ) : (
        !error && <p>正在读取内置检查…</p>
      )}
    </div>
  );
}
