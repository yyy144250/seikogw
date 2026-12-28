import { Sample } from "./Explore";
import {
  kinds,
  statuses,
  waterfall,
  elapsed,
  modelCost,
  type TraceRun,
  type TraceSpan,
  type TraceStatus,
} from "./traceRun";
import "./styles/traceRun.css";

export function Outcome({ status }: { status: TraceStatus }) {
  return (
    <span className="traceOutcome" data-status={status}>
      {statuses[status]}
    </span>
  );
}

function ModelDetails({ span }: { span: TraceSpan }) {
  const { usage, price, requestId } = span;
  return (
    <>
      <strong>
        {span.provider} / {span.model} · {modelCost(span)}
      </strong>
      {usage && (
        <div>
          输入 {usage.input.toLocaleString()} Token（含缓存{" "}
          {usage.cached?.toLocaleString() ?? "未上报"}） · 输出{" "}
          {usage.output.toLocaleString()} Token（含推理{" "}
          {usage.reasoning?.toLocaleString() ?? "未上报"}）
        </div>
      )}
      <div>
        {price ? (
          <>
            接收时的应用单价（美元 / 百万 Token） · 输入 {price.input} · 缓存{" "}
            {price.cached} · 输出 {price.output}
          </>
        ) : (
          "接收时没有应用单价快照"
        )}
      </div>
      {requestId && (
        <div>
          应用上报的网关请求 ID　{requestId}
          <Sample id={requestId}>核对本机请求 ↗</Sample>
          <small>两边可能使用不同单价，请勿合并计费。</small>
        </div>
      )}
    </>
  );
}

export function TraceWaterfall({ run }: { run: TraceRun }) {
  const rows = waterfall(run);
  return (
    <div className="traceTree">
      <div className="row">
        <Outcome status={run.status} />
        <strong>
          {run.app} / {run.environment}
        </strong>
        <time>{new Date(run.startedAt).toLocaleString()}</time>
        <span>耗时 {elapsed(run.durationMs)}</span>
      </div>
      <small>Trace ID　{run.traceId}</small>
      {!!run.dropped && (
        <p className="error">
          有 {run.dropped} 个步骤未保存，调用与费用可能不完整。
        </p>
      )}
      {!rows.length ? (
        <p>应用未上报步骤。</p>
      ) : (
        <>
          <div className="row traceLegend">
            <h2>执行时间线</h2>
            <small>按父子关系排列，共用同一时间轴。展开步骤查看明细。</small>
          </div>
          {rows.map(({ span, depth, parent, left, width }, i) => (
            <details className="traceSpan" key={span.id}>
              <summary>
                <span
                  className="traceName"
                  style={{ paddingLeft: Math.min(depth, 5) * 10 }}
                >
                  <small>
                    #{i + 1}　{kinds[span.kind]}
                    {parent && " · 上级 #" + parent}
                  </small>
                  <strong>{span.name}</strong>
                  {span.kind === "model" && (
                    <small>
                      {span.model} · {modelCost(span)}
                    </small>
                  )}
                </span>
                <Outcome status={span.status} />
                <span className="traceTrack" aria-hidden="true">
                  <span
                    data-kind={span.kind}
                    data-status={span.status}
                    style={{
                      left: "min(" + left + "%, 100% - 3px)",
                      width: width + "%",
                    }}
                  />
                </span>
                <span className="traceClock">
                  {elapsed(span.durationMs)}
                  <small>+{elapsed(span.startMs)}</small>
                </span>
              </summary>
              <div className="traceEvidence">
                {span.kind === "model" && <ModelDetails span={span} />}
                <div>
                  开始 +{span.startMs} ms · 结束 +
                  {span.startMs + span.durationMs} ms · Span ID　{span.id}
                </div>
              </div>
            </details>
          ))}
        </>
      )}
    </div>
  );
}
