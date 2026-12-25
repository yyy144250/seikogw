import { handoffSummary, type HandoffReport } from "./sessionCenter";
import { SessionSample } from "./SessionFindings";

export function SessionHandoffs({
  report: r,
  ...scope
}: {
  report: HandoffReport;
  session: string;
  snapshot: number;
}) {
  return (
    <details className="sessionFindings">
      <summary>
        工具交接 · {handoffSummary(r)}
        {r.Partial && "（证据不全）"}
      </summary>
      <small>
        按工具调用编号摘要核对。只记录首次携带结果的请求，重复携带不算新执行。回传内容可能为错误，不能确认操作成功。
      </small>
      {!!r.Ambiguous && (
        <small>编号重复、结果不一致或时间顺序不明确的记录无法可靠配对。</small>
      )}
      {r.Partial && (
        <small>
          部分调用缺少编号或可能达到采集上限。每次各取至多 128
          条，会话跟踪至多一万种编号。
        </small>
      )}
      {!!r.Samples?.length && (
        <small>最近六组以内，同一对请求间的并行工具合并展示。</small>
      )}
      {r.Samples?.map((pair, i) => (
        <div className="row" key={i}>
          <SessionSample {...scope} id={pair.Proposed}>
            提出 · {new Date(pair.At).toLocaleString()}
          </SessionSample>
          <SessionSample {...scope} id={pair.Returned}>
            回传 · {new Date(pair.ReturnAt).toLocaleString()}
          </SessionSample>
        </div>
      ))}
    </details>
  );
}
