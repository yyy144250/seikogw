import { isDemo } from "./remoteTask";
import { useState } from "react";
import { GitPullRequest } from "lucide-react";
import { Disclosure } from "./Disclosure";
import { api } from "./desktop";
import type { DesktopUI } from "./useDesktop";

type Check = {
  Suggestion: string;
  Evidence: string;
  Run: string;
  Name: string;
  Result: string;
  Note: string;
};
export type Handoff = {
  Running: boolean;
  Status: string;
  Accepted: boolean;
  ID: string;
  Project: string;
  Revision: string;
  Test: Check;
  Review: Check;
};

export function Handoffs({ ui }: { ui: DesktopUI }) {
  const runs = ui.state?.Runs || [];
  const free = runs.filter((r) => !r.Handoff && !isDemo(r.Model));
  const groups = new Map<string, Handoff>();
  for (const r of runs) if (r.Handoff) groups.set(r.Handoff.ID, r.Handoff);
  const [test, chooseTest] = useState(""),
    [review, chooseReview] = useState("");
  const [confirming, confirm] = useState("");
  const roles = [
    ["测试", test, chooseTest],
    ["审查", review, chooseReview],
  ] as const;
  const valid =
    test !== review &&
    roles.every(([, id]) => free.some((r) => r.Task.ID === id));
  return (
    <>
      <Disclosure
        icon={GitPullRequest}
        title="并行测试与审查"
        meta="独立工作区"
      >
        <small>
          先创建两个独立任务，再选择仓库记录
          HEAD。可手动交接，或选择两个设有次数上限的 Codex
          任务并行检查。仅核对提交，未提交的改动不会纳入版本校验。交接记录随两个入口全部结束或网关停止而清除。
        </small>
        <div className="row" style={{ flexWrap: "wrap", gap: 10 }}>
          {roles.map(([role, id, set]) => (
            <select
              key={role}
              aria-label={role + "任务"}
              disabled={ui.busy}
              value={id}
              onChange={(e) => set(e.target.value)}
            >
              <option value="">选择{role}任务</option>
              {free.map((r) => (
                <option key={r.Task.ID} value={r.Task.ID}>
                  {r.Task.Name} · {r.Task.ID.slice(0, 8)}
                </option>
              ))}
            </select>
          ))}
          <button
            disabled={ui.busy || !valid}
            onClick={() => ui.run(() => api().StartHandoff(test, review))}
          >
            选择仓库并关联
          </button>
        </div>
      </Disclosure>
      {[...groups.values()].map((h) => (
        <article className="runPanel" key={h.ID}>
          <div className="row">
            <h2 className="grow">
              {h.Project} · {h.Revision.slice(0, 10)}
            </h2>
            <strong>
              {h.Accepted
                ? "已验收"
                : [h.Test, h.Review].some((x) => x.Result === "fail")
                  ? "需要处理"
                  : [h.Test, h.Review].every((x) => x.Result === "pass")
                    ? "两项均已确认通过"
                    : "等待回报"}
            </strong>
          </div>
          <small>
            测试和审查均通过后可验收此提交 ·
            清除交接会移除两项结论，保留任务入口。
          </small>
          <div className="row">
            {confirming === h.ID && !h.Running && (
              <>
                <small>
                  两个只读 Codex 将向所选模型发送代码并分别消耗额度，最多运行 15
                  分钟。复跑将替换上次建议。
                </small>
                <button onClick={() => confirm("")}>取消</button>
              </>
            )}
            <button
              disabled={ui.busy || !!h.Test.Result || !!h.Review.Result}
              onClick={() => {
                if (!h.Running && confirming !== h.ID) return confirm(h.ID);
                confirm("");
                ui.run(() => api().ParallelChecks(h.ID, h.Running));
              }}
            >
              {h.Running
                ? "停止两项检查"
                : confirming === h.ID
                  ? "确认启动"
                  : "并行运行 Codex"}
            </button>
            <small role="status">{h.Status}</small>
          </div>
          {[h.Test, h.Review].map((item, i) => (
            <CheckRow
              key={item.Run}
              ui={ui}
              item={item}
              h={h}
              role={i ? "审查" : "测试"}
            />
          ))}
          <button
            disabled={
              ui.busy ||
              h.Accepted ||
              h.Test.Result !== "pass" ||
              h.Review.Result !== "pass"
            }
            onClick={() => ui.run(() => api().AcceptHandoff(h.ID))}
          >
            确认验收
          </button>
          <button
            className="endRun"
            disabled={ui.busy || h.Running}
            onClick={() => ui.run(() => api().ClearHandoff(h.ID))}
          >
            清除交接
          </button>
        </article>
      ))}
    </>
  );
}
function CheckRow({
  ui,
  item,
  h,
  role,
}: {
  ui: DesktopUI;
  item: Check;
  h: Handoff;
  role: string;
}) {
  const [note, edit] = useState("");
  const active = ui.state?.Runs.some((r) => r.Task.ID === item.Run);
  const prompt =
    "请对提交 " +
    h.Revision +
    " 进行" +
    role +
    "。先核对 HEAD 和工作区，版本不一致时停止并说明。请报告提交号、验证依据、结论及未覆盖项。";
  return (
    <div className="row">
      <b>
        {role} · {item.Name} · {item.Run.slice(0, 8)}
      </b>
      {item.Suggestion && (
        <details>
          <summary>Agent · {item.Suggestion}</summary>
          <pre style={{ whiteSpace: "pre-wrap", overflowWrap: "anywhere" }}>
            {item.Evidence || "未收到有效报告"}
          </pre>
          <small>请核实证据后填写结论，建议不会自动通过验收。</small>
        </details>
      )}
      {item.Result ? (
        <span className="grow" style={{ overflowWrap: "anywhere" }}>
          {item.Result === "pass" ? "通过" : "未通过"} · {item.Note}
        </span>
      ) : !active ? (
        <small>入口已结束，未回报</small>
      ) : (
        <>
          <button
            disabled={ui.busy}
            onClick={() =>
              ui.run(() => ui.copy(prompt), "已复制" + role + "说明")
            }
          >
            复制说明
          </button>
          <input
            className="grow"
            placeholder="填写结论，再选择工作区核对 HEAD"
            aria-label={role + "结论"}
            value={note}
            maxLength={300}
            onChange={(e) => edit(e.target.value)}
          />
          {["pass", "fail"].map((result) => (
            <button
              key={result}
              disabled={ui.busy || h.Running || !note.trim()}
              onClick={() =>
                ui.run(() => api().ReportCheck(h.ID, item.Run, result, note))
              }
            >
              {result === "pass" ? "通过" : "未通过"}
            </button>
          ))}
        </>
      )}
    </div>
  );
}
