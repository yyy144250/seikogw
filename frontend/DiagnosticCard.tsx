import { useContext, useState } from "react";
import { Navigate } from "./Advice";
import { generationLabel, transportLabel } from "./activity";
import { diagnosticSummary } from "./activityIssues";
import { auditSignals } from "./anomaly";
import { EnvironmentCheck } from "./Baselines";
import { api } from "./desktop";
import { useReport } from "./Explore";
import { Brief } from "./Brief";
import { FollowUp } from "./FollowUp";
import type { Call } from "./history";
import { Page, pages } from "./navigation";
import { purposeName } from "./purpose";
import { isDemo } from "./remoteTask";
import { RequestDetail } from "./RequestDetail";
import { WireTrace } from "./WireTrace";
import "./styles/diagnosticCard.css";

// Mount this only for the chosen health example or an open incident group.
// Never load one request per collapsed row or launch a probe.
export function DiagnosticSample({
  id,
  grouped,
  snapshot,
}: {
  id: string;
  grouped?: boolean;
  snapshot?: number;
}) {
  const { data, notice } = useReport([id, snapshot], () =>
    api().Activity({ ID: id, Snapshot: snapshot }),
  );
  const row = data?.Rows[0];
  return data ? (
    row?.ID === id ? (
      <DiagnosticCard key={id} row={row} sample grouped={grouped} />
    ) : (
      <small role="status">样本已不可用，请刷新。</small>
    )
  ) : (
    notice
  );
}

export function DiagnosticCard({
  row: r,
  sample = false,
  grouped = false,
  secondary = false,
}: {
  row: Call;
  sample?: boolean;
  grouped?: boolean;
  secondary?: boolean;
}) {
  const info = diagnosticSummary(r);
  const nav = useContext(Navigate);
  const page = info.target ? Page[info.target] : undefined;
  const [selected, show] = useState<Call>();
  const reviewable = !isDemo(r.Model) && !r.RelayOnly;
  const problem = r.Outcome === "failure" ? r.Problem : undefined;
  const actions =
    sample && reviewable ? (
      <>
        <button onClick={() => show(r)}>查看原请求</button>
        <Brief source={{ Kind: "request", ID: r.ID }} />
      </>
    ) : undefined;
  const attempts = r.Wire?.Attempts;
  const last =
    !r.Wire?.Truncated && attempts?.length === r.Attempts
      ? attempts?.at(-1)
      : undefined;
  return (
    <section
      className="diagnosticCard"
      data-problem={problem?.Code}
      aria-label="请求诊断"
    >
      <div className="row">
        <b className="grow">
          {grouped && problem && problem.Code !== "unknown_502"
            ? "最近一次失败"
            : info.title}
        </b>
        <small>
          {info.strength}
          {sample && " · " + new Date(r.At).toLocaleString()}
        </small>
      </div>
      {problem && (
        <div className="diagnosisPath">
          <span>
            网关记录 <b>{r.Status || "未知"}</b>
          </span>
          <span>
            上游响应{" "}
            <b>
              {problem.UpstreamStatus
                ? "HTTP " + problem.UpstreamStatus
                : "无状态码记录"}
            </b>
          </span>
          <span>
            {r.Attempts} 次尝试
            {r.Wire?.Attempts?.some((a) => a.Fallback) && " · 含协议回退"}
          </span>
        </div>
      )}
      <div className="diagnosisHint">{info.hint}</div>
      {reviewable && !secondary && problem ? (
        <FollowUp row={r} open={show} actions={actions} />
      ) : (
        actions && <div className="row">{actions}</div>
      )}
      <details>
        <summary>
          {!reviewable
            ? "原始证据"
            : secondary || problem
              ? "原始证据与基线"
              : "原始证据、基线与后续调用"}
        </summary>
        <div className="diagnosticEvidence">
          <div className="deliverySteps" aria-label="回复交付情况">
            <div>
              <small>上游连接</small>
              <b>
                {last?.Status && !last.Relay
                  ? "HTTP " + last.Status
                  : r.Attempts
                    ? "未知"
                    : "未发出"}
              </b>
            </div>
            <div>
              <small>协议结束</small>
              <b>{transportLabel(r)}</b>
            </div>
            <div data-result={r.Outcome}>
              <small>生成原因</small>
              <b>{generationLabel(r.Generation)}</b>
            </div>
          </div>
          <small>
            网关 {r.Status || "未知"} · {purposeName(r.Purpose)} ·{" "}
            {r.Model || "未知"} → {r.Upstream || "目标未知"} ·{" "}
            {r.AccountRef ? "账号 " + r.AccountRef.slice(0, 8) : "账号未核实"}
          </small>
          <small>
            协议完成无法证明任务已交付。换账号后成功也无法验证原账号已恢复。
          </small>
          {sample &&
            r.Audit &&
            auditSignals(r.Audit).map((text) => (
              <div className="bad" key={text}>
                {text}
              </div>
            ))}
          {problem && r.Failure && <small>网关提示 · {r.Failure}</small>}
          {r.Wire?.Attempts?.length ? (
            <WireTrace wire={r.Wire} />
          ) : (
            <small>{r.Attempts ? "逐次尝试未知" : "没有上游尝试记录"}</small>
          )}
          <div className="row">
            {sample && !reviewable && (
              <button onClick={() => show(r)}>查看原请求</button>
            )}
            {reviewable && <EnvironmentCheck row={r} />}
            {nav && page !== undefined && (
              <button className="bare" onClick={() => nav(page)}>
                查看{pages[page][0]} ↗
              </button>
            )}
          </div>
          {reviewable && !secondary && !problem && (
            <FollowUp row={r} open={show} />
          )}
        </div>
      </details>
      {selected && (
        <RequestDetail
          secondary={selected.ID !== r.ID}
          row={selected}
          close={() => show(undefined)}
        />
      )}
    </section>
  );
}
