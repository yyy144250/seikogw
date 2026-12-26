import { useEffect, useRef, useState } from "react";
import { RefreshCw } from "lucide-react";
import { api } from "./desktop";
import { usd } from "./activity";
import { SessionSample } from "./SessionFindings";
import { buckets } from "./contextShape";
import { coachTargets, targetLabel, type CoachTarget } from "./contextCoach";
import { contextChange, targetChange } from "./contextMetrics";
import {
  checkHint,
  checkRows,
  excludedReasons,
  hasMarker,
  runCheck,
  type CheckAction,
  type CostCheck,
} from "./costCheck";
import "./styles/costCheck.css";

type Status = {
  check: CostCheck | null;
  busy?: CheckAction;
  failed?: boolean;
  readAt?: number;
  cleared?: boolean;
};

export function CostCheckPanel({
  session,
  target,
  handoff,
}: {
  session: string;
  target?: CoachTarget;
  handoff?: boolean;
}) {
  const [state, set] = useState<Status>({ check: null, busy: "read" });
  const { check, busy, failed, readAt, cleared } = state;
  const saved = hasMarker(check);
  const label = targetLabel(check?.Target);
  const change = check && label && targetChange(check);
  const revision = useRef(0);

  async function run(action: CheckAction, selected?: CoachTarget) {
    const request = ++revision.current;
    set({ check, readAt, busy: action });
    try {
      const result = await runCheck(api(), session, action, check, selected);
      if (request === revision.current)
        set({ check: result, readAt: Date.now(), cleared: action === "clear" });
    } catch {
      if (request === revision.current) set({ check: null, failed: true });
    }
  }

  useEffect(() => {
    void run("read");
    return () => {
      revision.current++;
    };
  }, [session]);

  if (handoff && !saved && !busy && !failed) return null;
  return (
    <section className="costCheck" aria-label="调整前后复查" aria-busy={!!busy}>
      <div className="row">
        <b className="grow">调整前后复查{saved && label && " · " + label}</b>
        {saved && (
          <button
            className="bare"
            disabled={!!busy}
            onClick={() => run("clear")}
          >
            {busy === "clear" ? "正在清除…" : "清除标记"}
          </button>
        )}
        {saved || failed || busy === "read" ? (
          <button disabled={!!busy} onClick={() => run("read")}>
            <RefreshCw className={busy === "read" ? "spin" : ""} />
            {busy === "read" ? "正在读取…" : failed ? "重新读取" : "刷新复查"}
          </button>
        ) : (
          <StartCheck
            key={target || "general"}
            target={target}
            busy={!!busy}
            start={(selected) => run("start", selected)}
          />
        )}
      </div>
      {failed ? (
        <span role="alert">无法确认标记状态，请重新读取后再操作。</span>
      ) : (
        <>
          {change && (
            <strong className="coachResult">
              {label}
              {change}
            </strong>
          )}
          {(!busy || saved) && (
            <p role="status">
              {cleared && "已清除标记，原始请求已保留。"}
              {target && !check
                ? "先标记，再去原对话继续任务。之后在这里核对同条件请求的变化。"
                : checkHint(check)}
            </p>
          )}
          {check && saved && (
            <>
              <small>
                标记于 {new Date(check.CutAt).toLocaleString()}
                {readAt &&
                  " · 最近核对 " + new Date(readAt).toLocaleTimeString()}
                {" · "}此处会读取标记后的新请求
              </small>
              {check.State !== "changed" && (
                <>
                  {check.State === "waiting" && check.After.Excluded > 0 && (
                    <small>
                      未纳入后续样本的原因包括{excludedReasons(check.After)}。
                    </small>
                  )}
                  <Comparison check={check} session={session} />
                </>
              )}
            </>
          )}
        </>
      )}
    </section>
  );
}

function Comparison({
  check: c,
  session,
}: {
  check: CostCheck;
  session: string;
}) {
  const rows = checkRows(c, usd);
  return (
    <div className="sessionBilling">
      {c.Limited && (
        <small>
          Codex 原生登录未记录账号，只比较本会话的输入和上下文体积。
        </small>
      )}
      {rows.length > 0 && (
        <table aria-label="调整前后请求对比">
          <thead>
            <tr>
              <th scope="col">指标</th>
              <th scope="col">调整前 · {c.Before.Samples} 次</th>
              <th scope="col">调整后 · {c.After.Samples} 次</th>
            </tr>
          </thead>
          <tbody>
            {rows.map(({ label, before, after, bars }) => (
              <tr key={label}>
                <th scope="row">{label}</th>
                {[before, after].map((text, i) => (
                  <td key={i}>
                    {text}
                    {bars && (
                      <span aria-hidden className="costBar">
                        <i style={{ width: bars[i] * 100 + "%" }} />
                      </span>
                    )}
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      )}
      <ContextChange check={c} />
      <details className="sessionFindings">
        <summary>
          核对样本 · 调整前 {c.Before.Samples} 次，调整后 {c.After.Samples} 次
        </summary>
        <small>
          只取条件相符、成功且有计量的普通请求。标记前取最近 3 次，之后取最早 3
          次。按时间从早到晚排列。清除标记后可重新开始。
        </small>
        {[c.Before, c.After].map((w, i) => (
          <div className="row" key={i}>
            <div className="grow">
              {i ? "调整后" : "调整前"} · 选取 {w.Samples} 次
              <small>
                不符合条件 {w.Excluded} 次 · 超过上限 {w.Overflow} 次
              </small>
              {w.Excluded > 0 && <small>{excludedReasons(w)}</small>}
            </div>
            <div className="spendLinks">
              {w.IDs?.map((id, j) => (
                <SessionSample
                  session={session}
                  snapshot={c.Latest}
                  id={id}
                  key={c.Latest + ":" + id}
                >
                  {i ? "调整后" : "调整前"}第 {j + 1} 条
                </SessionSample>
              ))}
            </div>
          </div>
        ))}
      </details>
    </div>
  );
}

function ContextChange({ check }: { check: CostCheck }) {
  const result = contextChange(check);
  if (!result) return null;
  return (
    <details className="contextChange">
      <summary>上下文变化 · {result.summary}</summary>
      {result.rows.length ? (
        <>
          <small>
            各组按实际请求数计算入口 JSON 的平均字节数。变化为调整后减去调整前。
            {(check.Before.LegacyContext || check.After.LegacyContext) &&
              "沿用旧分类，命令和补丁结果可能计入消息。"}
          </small>
          <table aria-label="入口 JSON 每次平均字节数">
            <thead>
              <tr>
                <th scope="col">组成</th>
                <th scope="col">调整前</th>
                <th scope="col">调整后</th>
                <th scope="col">变化</th>
              </tr>
            </thead>
            <tbody>
              {result.rows.map(({ key, before, after, change, delta }) => (
                <tr key={key}>
                  <th scope="row">{buckets[key]}</th>
                  <td>{before}</td>
                  <td>{after}</td>
                  <td data-changed={!!delta}>{change}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </>
      ) : (
        <small>缺少完整的入口 JSON 结构，无法比较上下文体积。</small>
      )}
    </details>
  );
}

function StartCheck({
  target,
  busy,
  start,
}: {
  target?: CoachTarget;
  busy: boolean;
  start: (v?: CoachTarget) => void;
}) {
  const [value, choose] = useState(target ?? "");
  return (
    <>
      <select
        aria-label="复查目标"
        disabled={busy}
        value={value}
        onChange={(event) => choose(event.target.value)}
      >
        <option value="">整体消耗</option>
        {coachTargets.map((t) => (
          <option value={t} key={t}>
            {targetLabel(t)}
          </option>
        ))}
      </select>
      <button
        className={value ? "coachStart" : undefined}
        disabled={busy}
        onClick={() => start(coachTargets.find((t) => t === value))}
      >
        {busy ? "正在标记…" : value ? "开始跟踪" : "从现在开始"}
      </button>
    </>
  );
}
