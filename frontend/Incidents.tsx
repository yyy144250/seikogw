import { useState } from "react";
import { DiagnosticSample } from "./DiagnosticCard";
import { purposeName } from "./purpose";
import { EnvironmentCheck } from "./Baselines";
import { SlidersHorizontal } from "lucide-react";
import { incidentList } from "./incidentRows";
import { api } from "./desktop";
import { clientName } from "./activity";
import { useView, useRange, useReport, Sample } from "./Explore";
import "./styles/incidents.css";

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
  Title?: string;
  Similar?: boolean;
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
    Title?: string;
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
const shortDate = new Intl.DateTimeFormat("zh-CN", {
  month: "numeric",
  day: "numeric",
  hour: "2-digit",
  minute: "2-digit",
  second: "2-digit",
  hour12: false,
});

function Burst({
  burst: b,
}: {
  burst: NonNullable<Diagnosis["Bursts"]>[number];
}) {
  return (
    <div className="row incidentBurst">
      <div className="grow">
        <b>
          连续失败 {b.Count} 次 ·{" "}
          {b.Title || "网关 " + (b.Status || "状态未知")}
        </b>
        <small>
          {clientName(b.Client)} · {purposeName(b.Purpose)} · {b.Model} ·{" "}
          {shortDate.format(b.First)} 至 {shortDate.format(b.Last)} · #
          {b.Sample.slice(0, 8)}
        </small>
      </div>
      <Sample id={b.Sample}>查看最近一次</Sample>
    </div>
  );
}

function IncidentRow({
  item: { items, count, status, first },
  provider,
  outcome,
}: {
  item: ReturnType<typeof incidentList>[number];
  provider: string;
  outcome: string;
}) {
  const [expanded, toggle] = useState(false);
  const g = items[0];
  const sample = g.Samples[0];
  const folded = items.length > 1;
  return (
    <details
      className="issueRow"
      onToggle={(e) => toggle(e.currentTarget.open)}
    >
      <summary>
        <div>
          <b>
            {first && <span className="incidentFirst">先查</span>}
            {g.Title || g.Kind}
          </b>
          <small>
            {g.Status > 0 && "网关 " + g.Status + " · "}
            {g.Count > 1 && g.Similar
              ? count
              : `${g.Count > 1 ? "最近" : ""}${outcome} · ${count}`}
          </small>
        </div>
        <div className="incidentSource">
          {g.Model || "入口模型未知"} · {provider}
          {g.Account && " · 账号 " + g.Account}
          <small>
            {clientName(g.Client)} · {purposeName(g.Purpose)}
            {g.Project && " · " + g.Project}
          </small>
        </div>
        <div className="incidentTime">
          <time title={date(g.Last)}>{shortDate.format(g.Last)}</time>
          <small title={sample}>#{sample.slice(0, 8)}</small>
        </div>
        <div className="incidentState">
          <span
            className={
              g.State === "completed" ? "ok" : g.State === "failed" ? "bad" : ""
            }
          >
            {status}
          </span>
          <small>{expanded ? "收起" : "查看建议"}</small>
        </div>
      </summary>
      {expanded && (
        <div className="evidence">
          <div className="incidentReason">
            {folded && "仅按显示信息折叠，未认定为同一故障。"}
            {g.Reason}
          </div>
          <DiagnosticSample id={sample} grouped />
          <div className="row">
            {folded ? (
              items.map((item) => (
                <Sample key={item.Samples[0]} id={item.Samples[0]}>
                  {date(item.Last)} · #{item.Samples[0].slice(0, 8)}
                </Sample>
              ))
            ) : (
              <>
                <small>
                  {g.Count > 1 && "首次 " + date(g.First) + " · "}
                  最近 {date(g.Last)}
                </small>
                {g.Samples.map((id) => (
                  <Sample key={id} id={id}>
                    #{id.slice(0, 8)}
                  </Sample>
                ))}
              </>
            )}
          </div>
        </div>
      )}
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
  const [prioritize, order] = useView("incidentPriority", true);
  const keys = Object.keys(fields) as (keyof Filters)[];
  const active = keys.filter((k) => filters[k]);
  const args = { ...q, ...filters };
  const { data: d, notice } = useReport(
    [args, stamp],
    () => api().Diagnose(args),
    q.Until > q.From,
  );
  const rows = incidentList(d?.Groups ?? [], prioritize);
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
            <article className="incidentBursts">
              <Burst burst={d.Bursts[0]} />
              <details>
                <summary>
                  {d.Bursts.length > 1 && `另有 ${d.Bursts.length - 1} 组 · `}
                  连续失败的判断条件
                </summary>
                <small>
                  各入口从最近一次请求向前查 10 分钟，连续至少 3
                  次失败。现象相似，原因需逐条核对。
                </small>
                {d.Bursts.slice(1).map((b) => (
                  <Burst key={b.Sample} burst={b} />
                ))}
              </details>
            </article>
          )}
          <article className="incidentList">
            <div className="row incidentTotals">
              <h2>问题组 {d.Total}</h2>
              <span title="本机出口，每条请求只计主要信号">
                匹配 {d.Count} 次
              </span>
              <span title="不含仅现象相似的记录">
                同条件重复 {d.Recurring} 组
              </span>
              {d.Canceled > 0 && !filters.Outcome && !filters.Kind ? (
                <button
                  className="bare"
                  onClick={() =>
                    set({ ...filters, Outcome: "canceled", Offset: 0 })
                  }
                >
                  另有 {d.Canceled} 次取消
                </button>
              ) : (
                d.Canceled > 0 && <span>含取消 {d.Canceled} 次</span>
              )}
            </div>
            {!d.Groups?.length ? (
              <div className="row incidentEmpty">
                当前范围内没有匹配的问题组。
                {filters.Offset > 0 ? (
                  <button onClick={() => set({ ...filters, Offset: 0 })}>
                    返回首页
                  </button>
                ) : (
                  active.length > 0 && (
                    <button onClick={() => set({ Offset: 0 })}>清除筛选</button>
                  )
                )}
              </div>
            ) : (
              <>
                <div className="row incidentOrder">
                  <span className="grow">
                    本页 {d.Groups.length} 组
                    {rows.length < d.Groups.length && `（折叠为 ${rows.length} 行）`}
                    {" · "}后续 7 天内正常 {d.Verified} 组
                  </span>
                  <div
                    className="row segments"
                    role="group"
                    aria-label="本页排序"
                  >
                    <button
                      title="本页先看后续仍异常的组，再看同条件重复且最近失败的组"
                      aria-pressed={prioritize}
                      onClick={() => order(true)}
                    >
                      优先排查
                    </button>
                    <button
                      aria-pressed={!prioritize}
                      onClick={() => order(false)}
                    >
                      最近出现
                    </button>
                  </div>
                </div>
                {rows.map((item) => {
                  const g = item.items[0];
                  return (
                    <IncidentRow
                      key={g.Samples[0]}
                      item={item}
                      provider={label("Provider", g.Provider)}
                      outcome={label("Outcome", g.Outcome) || "未确认"}
                    />
                  );
                })}
              </>
            )}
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
