import { useState } from "react";
import { ChevronRight } from "lucide-react";
import { Figures, useReport, useView } from "./Explore";
import { api } from "./desktop";
import { Panel } from "./Panel";
import { Outcome, TraceWaterfall } from "./TraceWaterfall";
import { dollars, elapsed, kinds, type TraceScope } from "./traceRun";
import {
  pageSize,
  successNote,
  tracePage,
  type TraceQuery,
  type TraceReport,
  type TraceRow,
  type TraceStats,
  type Breakdown,
} from "./traceReport";

const stamp = (ms: number) =>
  new Date(ms).toLocaleString("zh-CN", {
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  });
function cost(row: TraceRow | Breakdown | TraceStats) {
  if (!row.priced) return "—";
  return (
    dollars(row.costUsd) +
    (row.priced < row.calls || ("dropped" in row && row.dropped)
      ? "（部分）"
      : "")
  );
}
function tokens(value: number, reports: number) {
  return reports ? value.toLocaleString() : "—";
}

function Summary({ s, status }: { s: TraceStats; status: string }) {
  return (
    <article>
      <Figures
        items={[
          [
            "成功率",
            (s.ok / s.runs).toLocaleString("zh-CN", {
              style: "percent",
              maximumFractionDigits: 1,
            }),
            s.runs + " 次运行 · 成功 " + s.ok,
          ],
          [
            "平均耗时",
            elapsed(s.durationMs / s.runs),
            "模型调用 " + s.calls + " 次",
          ],
          ["已计费用", cost(s), s.priced + " / " + s.calls + " 次调用已计价"],
          [
            status === "ok" ? "成功运行平均费用" : "每次成功费用",
            dollars(s.perSuccessUsd),
            status === "ok" && s.perSuccessUsd != null
              ? "已筛选成功，未计入失败费用"
              : successNote(s),
          ],
        ]}
      />
      <div className="row traceOutcomes">
        <span>运行失败 {s.error}</span>
        <span>取消 {s.canceled}</span>
        <span>未知 {s.unknown}</span>
        <span>模型调用失败 {s.modelErrors}</span>
      </div>
      <small>
        用量已上报 {s.metered} / {s.calls} 次 · 输入{" "}
        {tokens(s.input, s.metered)}（含缓存 {tokens(s.cached, s.cacheReports)}
        ，{s.cacheReports} 次报告） · 输出 {tokens(s.output, s.metered)}（含推理{" "}
        {tokens(s.reasoning, s.reasoningReports)}，{s.reasoningReports} 次报告）
        Token
      </small>
      {!!(s.dropped || s.calls > s.priced) && (
        <small className="traceGap">
          统计不完整。{!!s.dropped && <>缺失 {s.dropped} 个步骤。</>}
          {s.calls > s.priced && (
            <>
              有 {s.calls - s.priced}{" "}
              次模型调用未计价，请展开运行查看用量和单价。
            </>
          )}
        </small>
      )}
    </article>
  );
}

function BreakdownTable({ rows, view }: { rows: Breakdown[]; view: string }) {
  const steps = view === "按步骤";
  const stages = view === "费用归属";
  const label = steps ? "步骤" : stages ? "调用位置" : "模型";
  if (!rows.length) return <p>没有记录{label}。</p>;
  return (
    <>
      <small>
        {steps
          ? "步骤耗时可能重叠。查看哪一步花费最多，请切换到「费用归属」。"
          : stages
            ? "按发起模型请求的直接上级步骤归集费用。每次请求只算一次，失败和耗时按模型调用统计。"
            : "单价取自接收时的应用配置。用量和费用只汇总有记录的调用。"}
      </small>
      <div
        className="offlineTable traceTable"
        role="region"
        aria-label={label + "统计"}
        tabIndex={0}
      >
        <table>
          <thead>
            <tr>
              <th>{label}</th>
              <th>次数</th>
              <th>失败</th>
              <th>平均耗时</th>
              <th>输入 / 输出</th>
              <th>已计价</th>
              <th>已计费用</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((row) => {
              const model = !steps || row.kind === "model";
              return (
                <tr key={JSON.stringify([row.provider, row.kind, row.name])}>
                  <th scope="row">
                    {row.name}
                    <small>{row.kind ? kinds[row.kind] : row.provider}</small>
                  </th>
                  <td>{row.calls}</td>
                  <td>{row.errors}</td>
                  <td>{elapsed(row.durationMs / row.calls)}</td>
                  <td>
                    {row.metered ? (
                      <>
                        {row.input.toLocaleString()} /{" "}
                        {row.output.toLocaleString()}
                        <small>{row.metered} 次上报</small>
                      </>
                    ) : (
                      "—"
                    )}
                  </td>
                  <td>{model ? row.priced + " / " + row.calls : "—"}</td>
                  <td>{cost(row)}</td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
    </>
  );
}

function Details({
  scope,
  row,
  close,
}: {
  scope: TraceScope;
  row: TraceRow;
  close: () => void;
}) {
  const { data, notice } = useReport([scope, row.traceId], () =>
    api().TraceRun(scope, row.traceId),
  );
  return (
    <Panel title={"运行详情 · " + row.name} close={close}>
      <small>
        模型调用 {row.calls} 次 · 已计费用 {cost(row)} · 已计价 {row.priced} 次
        · 已上报用量 {row.metered} 次
      </small>
      {notice}
      {data && <TraceWaterfall run={data} />}
    </Panel>
  );
}

function Runs({ report, q, change }: Props) {
  const [row, pick] = useState<TraceRow>();
  const rows = report.rows ?? [];
  return (
    <>
      {row && (
        <Details scope={report.scope} row={row} close={() => pick(undefined)} />
      )}
      {report.stats.runs > pageSize && (
        <div className="row tracePager">
          <span className="grow" role="status">
            {q.offset + 1}–{q.offset + rows.length} / {report.stats.runs} 次
          </span>
          <button
            disabled={!q.offset}
            onClick={() => change(tracePage(q, report, -1))}
          >
            上一页
          </button>
          <button
            disabled={q.offset + pageSize >= report.stats.runs}
            onClick={() => change(tracePage(q, report, 1))}
          >
            下一页
          </button>
        </div>
      )}
      {rows.map((r) => (
        <button className="traceRow" key={r.traceId} onClick={() => pick(r)}>
          <span>
            <strong>{r.name}</strong>
            <small>
              {stamp(r.startedAt)} · {r.traceId.slice(0, 8)}
            </small>
          </span>
          <Outcome status={r.status} />
          <span>
            {elapsed(r.durationMs)}
            <small>{r.calls} 次模型调用</small>
          </span>
          <span>
            {cost(r)}
            <small>
              {r.dropped
                ? "缺失 " + r.dropped + " 步"
                : r.calls
                  ? r.priced + " / " + r.calls + " 已计价"
                  : "无模型调用"}
            </small>
          </span>
          <ChevronRight aria-hidden="true" />
        </button>
      ))}
    </>
  );
}

type Props = {
  report: TraceReport;
  q: TraceQuery;
  change: (query: TraceQuery) => void;
};
export function TraceResults(props: Props) {
  const [view, setView] = useView("trace.view", "运行记录");
  const { report } = props;
  return (
    <>
      <Summary s={report.stats} status={props.q.status} />
      {report.limited && (
        <small>
          操作或分组超过 256 项，列表仅显示部分分组，总计仍包含所有匹配运行。
        </small>
      )}
      <article>
        <div className="row pageTabs" role="group" aria-label="应用分析视图">
          {["运行记录", "费用归属", "按模型", "按步骤"].map((label) => (
            <button
              key={label}
              aria-pressed={view === label}
              onClick={() => setView(label)}
            >
              {label}
            </button>
          ))}
          <small>
            本地时间 {stamp(report.from)} 至 {stamp(report.to)}
          </small>
        </div>
        {view === "运行记录" ? (
          <Runs {...props} />
        ) : (
          <BreakdownTable
            view={view}
            rows={
              (view === "按步骤"
                ? report.steps
                : view === "费用归属"
                  ? report.stages
                  : report.models) ?? []
            }
          />
        )}
      </article>
    </>
  );
}
