import { useState, type ReactNode } from "react";
import { DiagnosticSample } from "./DiagnosticCard";
import { purposeName } from "./purpose";
import { EnvironmentCheck } from "./Baselines";
import { SlidersHorizontal } from "lucide-react";
import { incidentRows } from "./incidentRows";
import { api } from "./desktop";
import { clientName } from "./activity";
import { useView, useRange, useReport, Sample, Figures } from "./Explore";
const fields = {
  Kind: "故障类型",
  Outcome: "请求结果",
  Client: "客户端",
  Project: "项目",
  Model: "入口模型",
  Provider: "供应商",
  Account: "账号",
};
type Filters = Partial<Record<keyof typeof fields, string>>;
type Group = Required<Filters> & {
  Purpose?: string;
  First: number;
  Last: number;
  Samples: string[];
  Status: number;
  Count: number;
  Reason: string;
  State: string;
};
export type Diagnosis = {
  Choices: Record<string, string[]>;
  Bursts?: {
    Client: string;
    Model: string;
    Purpose: string;
    Status: number;
    Count: number;
    Sample: string;
    First: number;
    Last: number;
  }[];
  Groups: Group[] | null;
  Total: number;
  Count: number;
  Verified: number;
  Recurring: number;
  Canceled: number;
};
const date = (t: number) => new Date(t).toLocaleString();
function IncidentRow({
  sample,
  summary,
  children,
}: {
  sample: string;
  summary: ReactNode;
  children: ReactNode;
}) {
  const [expanded, toggle] = useState(false);
  return (
    <details
      className="issueRow"
      onToggle={(e) => toggle(e.currentTarget.open)}
    >
      {summary}
      <div className="evidence">
        {expanded && <DiagnosticSample id={sample} />}
        {children}
      </div>
    </details>
  );
}
export function Incidents({ names }: { names: Map<number, string> }) {
  const { q, stamp, toolbar } = useRange("incidents");
  const [filters, set] = useView<Filters & { Offset: number }>(
    "incidentFilters",
    { Offset: 0 },
  );
  const [expanded, expand] = useView("incidentFiltersOpen", false);
  const keys = Object.keys(fields) as (keyof Filters)[];
  const active = keys.filter((k) => filters[k]);
  const args = { ...q, ...filters };
  const { data: d, notice } = useReport(
    [args, stamp],
    () => api().Diagnose(args),
    q.Until > q.From,
  );
  function label(k: string, v: string) {
    return k === "Client"
      ? clientName(v)
      : k === "Provider"
        ? names.get(+v) ||
          (+v === -2 ? "订阅" : +v ? "供应商 #" + v : "未选线路")
        : k === "Outcome"
          ? {
              canceled: "取消",
              success: "成功伴随提示",
              failure: "失败",
              unknown: "未确认",
            }[v] || v
          : v;
  }
  return (
    <div className="explore diagnostics">
      <div className="row">
        <div
          className="grow"
          onChange={() => set({ ...filters, Offset: 0 })}
          onClick={(e) => {
            if ((e.target as HTMLElement).closest("button"))
              set({ ...filters, Offset: 0 });
          }}
        >
          {toolbar}
        </div>
        <EnvironmentCheck />
        <button
          className="incidentFilter"
          aria-expanded={expanded}
          onClick={() => expand(!expanded)}
        >
          <SlidersHorizontal /> 筛选{active.length > 0 && " · " + active.length}
        </button>
      </div>
      {!expanded && active.length > 0 && (
        <div className="row">
          {active.map((k) => (
            <button
              key={k}
              className="incidentFilter"
              aria-label={"移除" + fields[k] + "筛选"}
              onClick={() => set({ ...filters, [k]: "", Offset: 0 })}
            >
              {fields[k]} · {label(k, filters[k]!)} ×
            </button>
          ))}
        </div>
      )}
      {expanded && (
        <div className="facets">
          {keys.map((k) => (
            <select
              key={k}
              value={filters[k] || ""}
              aria-label={fields[k]}
              onChange={(e) =>
                set({ ...filters, [k]: e.target.value, Offset: 0 })
              }
            >
              <option value="">{fields[k]}</option>
              {Array.from(new Set([filters[k], ...(d?.Choices[k] || [])])).map(
                (v) =>
                  v && (
                    <option key={v} value={v}>
                      {label(k, v)}
                    </option>
                  ),
              )}
            </select>
          ))}
          <button onClick={() => set({ Offset: 0 })}>重置</button>
        </div>
      )}
      {notice}
      {d && (
        <>
          {!!d.Bursts?.length && (
            <article>
              <h2>连续失败</h2>
              <small>
                各入口按最近一次请求向前查 10
                分钟。仅合并相似现象，展开样本核对原因。
              </small>
              {d.Bursts.map((b) => (
                <div key={b.Sample} className="row key">
                  <div className="grow" style={{ overflowWrap: "anywhere" }}>
                    <b>
                      {purposeName(b.Purpose)} · {b.Count} 次失败 · HTTP{" "}
                      {b.Status}
                    </b>
                    <small>
                      {clientName(b.Client)} · {b.Model} · {date(b.First)} 至{" "}
                      {date(b.Last)}
                    </small>
                  </div>
                  <Sample id={b.Sample}>查看最近一次</Sample>
                </div>
              ))}
            </article>
          )}
          <article>
            <Figures
              items={[
                ["匹配请求", d.Count, "每条只计主要信号"],
                ["问题组", d.Total],
                ["多次出现", d.Recurring, "按相同入口和条件"],
                [
                  "后续正常",
                  d.Verified + " / " + (d.Groups?.length || 0),
                  "本页 · 后续 7 天",
                ],
              ]}
            />
          </article>
          <small>
            本机出口 · 按最近出现排序。取消 {d.Canceled}{" "}
            次，默认单列。展开查看请求样本和处理建议。
          </small>
          <article>
            {!d.Groups?.length && <p>当前筛选下暂无待核对的请求。</p>}
            {incidentRows(d.Groups ?? []).map((items) => {
              const g = items[0];
              const folded = items.length > 1;
              return (
                <IncidentRow
                  key={g.Samples[0]}
                  sample={g.Samples[0]}
                  summary={
                    <summary>
                      <div>
                        <b>
                          {g.Kind}
                          {!!g.Status && ` · HTTP ${g.Status}`}{" "}
                          <span className="issueCount">
                            {folded
                              ? `本页 ${items.length} 条相似记录`
                              : `${g.Count} 次`}
                          </span>
                        </b>
                        <small>
                          {clientName(g.Client)} · {purposeName(g.Purpose)} ·{" "}
                          {g.Model} · {label("Provider", g.Provider)}{" "}
                          {g.Account}
                        </small>
                      </div>
                      <time title={date(g.Last)}>
                        {new Date(g.Last).toLocaleString("zh-CN", {
                          month: "numeric",
                          day: "numeric",
                          hour: "2-digit",
                          minute: "2-digit",
                          second: "2-digit",
                          hour12: false,
                        })}
                      </time>
                      <span
                        className={
                          g.State === "completed"
                            ? "ok"
                            : g.State === "failed"
                              ? "bad"
                              : ""
                        }
                      >
                        {{
                          completed: "后续正常",
                          changed: "条件变化",
                          failed: "仍有异常",
                          handoff: "工具交接",
                        }[g.State] || "待核对"}
                      </span>
                    </summary>
                  }
                >
                  {folded ? (
                    <>
                      <small>
                        仅按显示信息折叠，未认定为同一故障。{g.Reason}
                        {g.Project && " · " + g.Project}
                      </small>
                      <div className="row">
                        {items.map((item) => (
                          <Sample key={item.Samples[0]} id={item.Samples[0]}>
                            {date(item.Last)} · {item.Samples[0].slice(0, 8)}
                          </Sample>
                        ))}
                      </div>
                    </>
                  ) : (
                    <>
                      <small>
                        首次 {date(g.First)}　最近 {date(g.Last)}　{g.Project}
                      </small>
                      <p>{g.Reason}</p>
                      <div className="row">
                        {g.Samples.map((id) => (
                          <Sample key={id} id={id} />
                        ))}
                      </div>
                    </>
                  )}
                </IncidentRow>
              );
            })}
          </article>
          {d.Total > 30 && (
            <div className="row">
              <button
                disabled={!filters.Offset}
                onClick={() => set({ ...filters, Offset: filters.Offset - 30 })}
              >
                上一页
              </button>
              {filters.Offset / 30 + 1} / {Math.ceil(d.Total / 30)}
              <button
                disabled={filters.Offset + 30 >= d.Total}
                onClick={() => set({ ...filters, Offset: filters.Offset + 30 })}
              >
                下一页
              </button>
            </div>
          )}
        </>
      )}
    </div>
  );
}
