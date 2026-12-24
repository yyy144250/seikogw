import { useState } from "react";
import { WireTrace, label } from "../WireTrace";
import { Report, Result, observation, reason } from "./report";
import { Compare, Example, Sample, taskName, patchName } from "./Compare";

export function Patch({ patch, title }: { patch?: Sample; title: string }) {
  return patch ? (
    <details className="benchFold">
      <summary>{title} · 查看内置补丁</summary>
      <code>
        {patch.Files.join(" · ")}
        <br />
        SHA256 {patch.SHA256}
      </code>
      <pre>
        {patch.Body.split("\n").map((line, i) => (
          <div
            key={i}
            className={
              line.startsWith("+") ? "pass" : line.startsWith("-") ? "miss" : ""
            }
          >
            {line || " "}
          </div>
        ))}
      </pre>
    </details>
  ) : (
    <small>报告未保存补丁正文，未匹配内置材料，代码差异不可用。</small>
  );
}
function Requests({ result: r }: { result: Result }) {
  const tr = r.generation.trace;
  if (r.state === "planned") return <small>未执行，无请求证据</small>;
  if (!tr?.Requests?.length) return <small>未观察到请求</small>;
  let offset = 0;
  return (
    <>
      {tr.Truncated && <b className="miss">追踪已截断</b>}
      {tr.Requests.map((q, i) => {
        const notes = (q.Wire.Attempts ?? []).map((a) => {
          const recv = tr.Received?.[offset++];
          return (
            "档位" +
            observation(
              r.trial.effort,
              a.Effort,
              a.Protocol === "/v1/chat/completions",
            ) +
            " · 模拟接收端 " +
            (recv
              ? recv.Model +
                " " +
                recv.Protocol +
                " " +
                label(recv.Effort) +
                " · " +
                observation(r.trial.effort, recv.Effort)
              : "未观察到")
          );
        });
        return (
          <div key={i}>
            <p>
              请求 {i + 1} · {q.Model} · 指定 {r.trial.effort} → 入口{" "}
              {label(q.Wire.Inbound)} ·{" "}
              {observation(r.trial.effort, q.Wire.Inbound)}
            </p>
            {notes.length ? (
              <WireTrace wire={q.Wire} observations={notes} />
            ) : (
              <small>未观察到上游尝试</small>
            )}
            <small>
              {q.Usage?.Source === "fixture"
                ? "模拟上报 · 输入 " +
                  q.Usage.Input +
                  " / 输出 " +
                  q.Usage.Output
                : "Token 未知"}
            </small>
          </div>
        );
      })}
    </>
  );
}
export function Evidence({
  report: r,
  examples,
}: {
  report: Report;
  examples: Example[];
}) {
  const [index, pick] = useState(0);
  const pairs = r.summary.Pairs,
    p = pairs[index],
    diff = p.Engineering.diff;
  const runs = [p.MediumID, p.HighID].map((id) =>
    r.experiment.results.find((x) => x.trial.id === id)!,
  );
  const title = (i: number) => {
    const v = runs[i].evaluation;
    return (
      (i ? "B · High" : "A · Medium") +
      (v ? " · " + patchName(v.candidate) : "")
    );
  };
  return (
    <article className="benchPanel">
      <div className="benchLine">
        <h2>补丁验收对比</h2>
        <select
          aria-label="选择配对轮次"
          value={index}
          onChange={(e) => pick(+e.target.value)}
        >
          {pairs.map((item, i) => (
            <option key={i} value={i}>
              {taskName(item.Task)} · 第 {item.Repeat} 次
              {item.Engineering.diff
                ? item.Engineering.diff.regressed
                  ? " · 有回归"
                  : item.Engineering.diff.fixed
                    ? " · 有修复"
                    : " · 无变化"
                : " · 缺少可比证据"}
            </option>
          ))}
        </select>
      </div>
      <p>
        {p.Task === "stream-format"
          ? "当上游标错响应类型时，网关能否识别有效的流，避免误报 502？"
          : "切换到 Chat 协议后，网关能否保留指定档位，同时避免给未指定的请求强加 high？"}
      </p>
      {runs[0].evaluation?.patchSha256 &&
        runs[0].evaluation.patchSha256 === runs[1].evaluation?.patchSha256 && (
          <b>两组验收的是同一份补丁，Medium / High 仅表示请求配置。</b>
        )}
      {diff ? (
        <Compare key={index} diff={diff} left={title(0)} right={title(1)} />
      ) : (
        <p>
          工程结果无法直接比较 ·{" "}
          {p.Engineering.reasons?.map(reason).join(" · ")}
        </p>
      )}
      <details className="benchFold">
        <summary>请求与计量说明</summary>
        <small>
          {p.GenerationGaps?.map(reason).join(" · ") ||
            "两边请求档位与配置一致"}{" "}
          · 计量{p.Metering === "complete" ? "完整" : "不完整"} ·
          耗时仅供参考。请求字段无法证明模型身份和内部计算量。
        </small>
      </details>
      {runs.map((result, i) => {
        const { evaluation: v, generation: g, trial: t } = result;
        const patch = examples.find((e) => e.Task.id === p.Task)?.Patches[
          v?.candidate ?? ""
        ];
        return (
          <details key={t.id} className="benchFold">
            <summary>{title(i)} · 请求与验收证据</summary>
            <Requests result={result} />
            <code>
              轮次 {t.id} · 生成 {g.id ?? "未知"} · 验收 {v?.id ?? "未知"}
              <br />
              起点 {t.base}
            </code>
            {v && (
              <>
                <code>
                  {v.conditions.toolchain} · 规则 v{v.conditions.ruleRevision} ·{" "}
                  {v.conditions.rulesSha256}
                  <br />
                  变更 {v.changed?.join(" · ") || "未知"}
                  <br />
                  补丁 {v.patchSha256}
                </code>
                <Patch
                  title={title(i)}
                  patch={
                    patch &&
                    v.patchSha256 === patch.SHA256 &&
                    g.sha256 === patch.SHA256
                      ? patch
                      : undefined
                  }
                />
              </>
            )}
          </details>
        );
      })}
    </article>
  );
}
