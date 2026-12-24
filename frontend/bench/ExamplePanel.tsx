import { useEffect, useRef, useState } from "react";
import { api } from "../desktop";
import { Compare, Diff, Example, patchName } from "./Compare";
import { Patch } from "./Evidence";
import { duration } from "./report";
import { taskExplanation, taskQuestion } from "./tasks";

type Recheck = {
  Diff: Diff;
  Toolchain: string;
  ElapsedNS: [number, number];
};

export function ExamplePanel({
  example: e,
  disabled,
}: {
  example: Example;
  disabled: boolean;
}) {
  const [result, setResult] = useState<Recheck>();
  const [busy, setBusy] = useState("");
  const [error, fail] = useState("");
  const mounted = useRef(false);
  const running = useRef(false);
  useEffect(() => {
    mounted.current = true;
    return () => {
      mounted.current = false;
      if (running.current)
        void api()
          .BenchCancel("recheck")
          .catch(() => {});
    };
  }, []);

  async function recheck() {
    fail("");
    setBusy("正在选择仓库");
    try {
      const repo = await api().BenchChooseRepo();
      if (!repo || !mounted.current) return;
      running.current = true;
      setResult(undefined);
      setBusy("正在准备历史快照、编译和验收两份补丁");
      const raw = await api().BenchRecheck(e.Task.id);
      if (mounted.current) setResult(JSON.parse(raw));
    } catch (err) {
      if (mounted.current) fail(String(err));
    } finally {
      running.current = false;
      if (mounted.current) setBusy("");
    }
  }
  return (
    <article className="benchPanel">
      <h2>{taskQuestion(e.Task.id)}</h2>
      <p>{taskExplanation(e.Task.id) ?? e.Task.brief}</p>
      <div className="benchPreview">
        <div className="benchLine">
          <b role="status">
            {busy || (result ? "本机复验 · 实测结果" : "教学示例 · 预期结果")}
          </b>
          {running.current ? (
            <button
              onClick={() =>
                api()
                  .BenchCancel("recheck")
                  .catch((err) => fail(String(err)))
              }
            >
              取消复验
            </button>
          ) : (
            <button disabled={disabled || !!busy} onClick={recheck}>
              选择仓库并复验 A / B
            </button>
          )}
        </div>
        <small>
          起点 {e.Task.base.slice(0, 7)} ·{" "}
          {result
            ? result.Toolchain +
              " · 验收耗时 A " +
              duration(result.ElapsedNS[0]) +
              " / B " +
              duration(result.ElapsedNS[1])
            : "请选择可信的 SeikoGW 完整仓库。使用 Git、Go 1.26+ 和本地依赖缓存，在临时副本执行内置代码，不修改仓库。"}
        </small>
        {error && (
          <small className="miss" role="alert">
            {error}
          </small>
        )}
      </div>
      {!busy && (
        <Compare
          key={result ? "actual" : "expected"}
          diff={result?.Diff ?? e.Diff}
          left={"A · " + patchName(e.Baseline)}
          right="B · 完整修复"
        />
      )}
      <small>
        只验证本题覆盖的工程行为。复验结果仅在当前页显示，不计入模拟实验。尚未接入真实模型，无法判断模型能力或线上故障是否已恢复。
      </small>
      <Patch title="A" patch={e.Patches[e.Baseline]} />
      <Patch title="B" patch={e.Patches.fixed} />
    </article>
  );
}
