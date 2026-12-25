import { DiagnosticSample } from "./DiagnosticCard";
import { lazy, Suspense, useEffect, useState } from "react";
import { ListChecks, Gauge, Search, ArrowUpRight } from "lucide-react";
import { useView } from "./Explore";
import { api } from "./desktop";
import { Disclosure } from "./Disclosure";
import { Panel } from "./Panel";
import { RequestDetail } from "./RequestDetail";
import { auditSignals } from "./anomaly";
import {
  chartLabels,
  trendValue,
  comparable,
  change,
  warnings,
  rate,
  evidence,
  type Chart,
  type AccountHealth,
  type Metrics,
  type HealthLine,
  type Series,
} from "./health";
import type { Call } from "./history";

const QualityReview = lazy(() =>
  import("./QualityReview").then(({ QualityReview }) => ({
    default: QualityReview,
  })),
);

function Trend({ m, open }: { m: Metrics; open: (id: string) => void }) {
  const [metric, pick] = useView<Chart>("health.chart", "completion");
  if (!m.Trend?.length) return null;
  const values = m.Trend.map((p) => trendValue(p, metric));
  const latency = metric === "latency";
  const scale = latency ? Math.max(1, ...values.map((x) => x.value ?? 0)) : 100;
  return (
    <div>
      <div className="row">
        <b className="grow">本期分段</b>
        <div className="sources">
          {(Object.keys(chartLabels) as Chart[]).map((c) => (
            <button key={c} aria-pressed={metric === c} onClick={() => pick(c)}>
              {chartLabels[c]}
            </button>
          ))}
        </div>
      </div>
      <div className="qualityBars">
        {m.Trend.map((p, i) => {
          const { value, samples, request } = values[i];
          const time = new Date(p.From);
          const bucket =
            p.Until - p.From < 86400000
              ? time.getHours() + "时"
              : time.getMonth() + 1 + "/" + time.getDate();
          const label =
            value === null
              ? "—"
              : latency
                ? Math.round(value) + " ms"
                : value.toFixed(1) + "%";
          const title =
            time.toLocaleString() +
            " 至 " +
            new Date(p.Until).toLocaleString() +
            " · " +
            label +
            " · " +
            samples +
            " 条";
          const bar = (
            <>
              <b>{label}</b>
              <span className="qualityTrack">
                {value !== null && (
                  <span style={{ height: (100 * value) / scale + "%" }} />
                )}
              </span>
              <span>{bucket}</span>
              <small>{samples} 条</small>
            </>
          );
          return request ? (
            <button
              key={p.From}
              data-sparse={samples < 20}
              onClick={() => open(request)}
              title={title}
              aria-label={title + " · 查看请求"}
            >
              {bar}
            </button>
          ) : (
            <div key={p.From} title={title} data-sparse={samples < 20}>
              {bar}
            </div>
          );
        })}
      </div>
      <small>
        短横线表示无样本。浅色柱不足 20 条，仅展示观察值。点选可核对
        {latency
          ? "对应耗时样本"
          : metric === "missing"
            ? "最近一次缺少结束事件的请求"
            : "该段最近请求"}
        。
      </small>
    </div>
  );
}

const fraction = (n: number, total: number) =>
  total ? n + " / " + total + " · " + rate(n, total) : "—";
const fields: [string, (m: Metrics) => string | number][] = [
  ["有效请求", (m) => m.Requests],
  ["正常完成", (m) => fraction(m.Success, m.Requests)],
  ["明确失败", (m) => fraction(m.Failed, m.Requests)],
  ["未确认", (m) => fraction(m.Unconfirmed, m.Requests)],
  ["客户端取消 / 生成受限", (m) => m.Canceled + " / " + m.GenerationLimited],
  ["其中输出截断", (m) => m.Truncated],
  [
    "首段 P50 / P95",
    (m) =>
      m.FirstSamples
        ? Math.round(m.P50) +
          " / " +
          Math.round(m.P95) +
          " ms · " +
          m.FirstSamples +
          " 条"
        : "—",
  ],
  [
    "有效输出速度",
    (m) =>
      m.SpeedSamples
        ? m.OutputRate.toFixed(1) + " Token/s · " + m.SpeedSamples + " 条"
        : "—",
  ],
  [
    "平均上报输出",
    (m) =>
      m.OutputSamples
        ? Math.round(m.MeanOutput) + " Token · " + m.OutputSamples + " 条"
        : "—",
  ],
  ["最终限流 429", (m) => m.Limited],
  ["多次尝试的请求", (m) => m.Retried],
  [
    "重试 / 协议回退 / 未分类",
    (m) => m.Retries + " / " + m.Fallbacks + " / " + m.Unclassified,
  ],
  ["流式缺少结束事件", (m) => fraction(m.Interrupted, m.Streams)],
  ["流内失败或未完成", (m) => fraction(m.StreamFailures, m.Streams)],
  ["计量覆盖率", (m) => fraction(m.Measured, m.Success)],
  ["缓存读取上报率", (m) => fraction(m.CacheSamples, m.Measured)],
  ["计量矛盾", (m) => fraction(m.UsageFlags, m.UsageSamples)],
  ["文本偏高", (m) => fraction(m.TextFlags, m.TextSamples)],
  ["返回模型标识差异", (m) => fraction(m.NameFlags, m.NameSamples)],
  ["指定档位与出站不同", (m) => fraction(m.EffortFlags, m.EffortSamples)],
];

function Request({
  id,
  snapshot,
  name,
  close,
}: {
  id: string;
  snapshot: number;
  name: string;
  close: () => void;
}) {
  const [row, show] = useState<Call | null>();
  useEffect(() => {
    let active = true;
    api()
      .Activity({ ID: id, Snapshot: snapshot })
      .then(({ Rows }) => {
        if (active) show(Rows[0]?.ID === id ? Rows[0] : null);
      })
      .catch(() => {
        if (active) show(null);
      });
    return () => {
      active = false;
    };
  }, [id, snapshot]);
  return row ? (
    <RequestDetail row={row} close={close} provider={name} />
  ) : (
    <Panel title="请求证据" close={close}>
      <p role="status">
        {row === null ? "该记录无法读取，请刷新后重试。" : "正在查找原始请求…"}
      </p>
    </Panel>
  );
}

function accountKey(a: AccountHealth) {
  return JSON.stringify([a.SourceKind, a.AccountRef]);
}
function accountName(a: AccountHealth) {
  if (a.SourceKind === "anonymous") return "免密访问";
  if (!a.AccountRef) return "账号未记录";
  return a.SourceKind === "api"
    ? "API · " + a.AccountRef
    : "账号 · " + a.AccountRef.slice(0, 8);
}

export function HealthDetail({
  line,
  snapshot,
  name,
  from,
  until,
}: {
  line: HealthLine;
  snapshot: number;
  name: string;
  from: number;
  until: number;
}) {
  const [key, pick] = useView(
    "health.account." + JSON.stringify([line.Provider, line.Model]),
    "",
  );
  const [request, open] = useState("");
  const account = line.Accounts?.find((x) => accountKey(x) === key);
  const series: Series = account ?? line;
  const { Current: m, Previous: b } = series;
  const flags = warnings(series, from);
  const examples = evidence(m);
  const previous = evidence(b);
  const recent = account ? null : line.Recent;
  return (
    <article className="runPanel">
      <div className="row">
        <h2 className="grow">
          {name} · {line.Model}
        </h2>
        {!!line.Accounts?.length && (
          <select
            value={account ? key : ""}
            aria-label="查看指定账号"
            onChange={(e) => pick(e.target.value)}
          >
            <option value="">全部账号</option>
            {line.Accounts.map((a) => (
              <option key={accountKey(a)} value={accountKey(a)}>
                {accountName(a)} · 本期有效 {a.Current.Requests} 次
              </option>
            ))}
          </select>
        )}
      </div>
      <div className="qualityCounters">
        <div>
          <small>正常完成</small>
          <b>{rate(m.Success, m.Requests)}</b>
          <small>
            {m.Success} / {m.Requests}
          </small>
        </div>
        <div>
          <small>明确失败</small>
          <b>{rate(m.Failed, m.Requests)}</b>
          <small>
            {m.Failed} / {m.Requests}
          </small>
        </div>
        <div>
          <small>未确认</small>
          <b>{rate(m.Unconfirmed, m.Requests)}</b>
          <small>
            {m.Unconfirmed} / {m.Requests}
          </small>
        </div>
        <div>
          <small>输出截断</small>
          <b>{m.Truncated} 次</b>
          <small>生成受限共 {m.GenerationLimited} 次</small>
        </div>
      </div>
      <small>
        本期共 {m.Requests + m.GenerationLimited + m.Canceled} 次请求，另列取消{" "}
        {m.Canceled} 次与生成受限。
        {comparable(m, b)
          ? "完成率较上期" + change(m, b)
          : m.Legacy + b.Legacy
            ? "两期含 " +
              (m.Legacy + b.Legacy) +
              " 条旧口径记录，暂不比较完成率。"
            : "两期有效请求各满 20 条后比较完成率。"}
      </small>
      {!!flags.length && (
        <div role="status" className="qualityAlert">
          <div>
            {flags.map((x) => (
              <div key={x}>{x}</div>
            ))}
          </div>
        </div>
      )}
      {!!(m.EffortFlags + m.NameFlags + m.Interrupted + m.UsageFlags) && (
        <b>
          建议核对下方证据 · 缺少结束 {m.Interrupted} 次 · 档位差异{" "}
          {m.EffortFlags} 次 · 标识差异 {m.NameFlags} 次 · 计量矛盾{" "}
          {m.UsageFlags} 次
        </b>
      )}
      {!!(m.Requests + b.Requests) && (
        <Suspense fallback={<small role="status">正在加载复核面板…</small>}>
          <QualityReview
            query={{
              Provider: line.Provider,
              Model: line.Model,
              From: from,
              Until: until,
              Snapshot: snapshot,
              SourceKind: account?.SourceKind ?? "",
              AccountRef: account?.AccountRef ?? "",
              SingleAccount: !!account,
            }}
            open={open}
          />
        </Suspense>
      )}
      {m.Diagnostic && (
        <DiagnosticSample id={m.Diagnostic} snapshot={snapshot} />
      )}
      <Trend m={m} open={open} />
      {(!!examples.length || !!previous.length || !!recent?.length) && (
        <Disclosure
          icon={Search}
          title="核对原始请求"
          meta={"本期 " + examples.length + " 条样本"}
        >
          {[examples, previous].map(
            (list, i) =>
              list.length > 0 && (
                <div key={i}>
                  <small>
                    {i ? "上期" : "本期"} ·
                    每种信号选一条样本，多项信号可关联同一条请求
                  </small>
                  {list.map(([id, labels]) => (
                    <button
                      key={id}
                      className="qualityExample"
                      onClick={() => open(id)}
                    >
                      <span className="grow">{labels.join(" · ")}</span>
                      {id.slice(0, 8)}
                      <ArrowUpRight />
                    </button>
                  ))}
                </div>
              ),
          )}
          {!!recent?.length && (
            <>
              <small>本期待核对 · 最近 {recent.length} 条</small>
              {recent.map((e) => (
                <button
                  className="qualityExample"
                  key={e.ID}
                  onClick={() => open(e.ID)}
                >
                  <span className="grow">
                    {new Date(e.At).toLocaleString()} ·{" "}
                    {(e.Audit && auditSignals(e.Audit).join(" · ")) ||
                      "网关 " + e.Status}
                  </span>{" "}
                  {e.ID.slice(0, 8)} <ArrowUpRight />
                </button>
              ))}
            </>
          )}
        </Disclosure>
      )}
      <Disclosure
        icon={Gauge}
        title="完整指标与上期对照"
        meta={m.Requests + " / " + b.Requests + " 条有效请求"}
      >
        <small>
          上期 {new Date(2 * from - until).toLocaleString()} 至{" "}
          {new Date(from).toLocaleString()}。短横线表示无适用样本。
        </small>
        <table className="qualityTable">
          <thead>
            <tr>
              <th>指标</th>
              <th>本期</th>
              <th>上期</th>
            </tr>
          </thead>
          <tbody>
            {fields.map(([title, read]) => (
              <tr key={title}>
                <th scope="row">{title}</th>
                <td>{read(m)}</td>
                <td>{read(b)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </Disclosure>
      {!account && !!line.Checks?.length && (
        <Disclosure
          icon={ListChecks}
          title="质量抽查"
          meta={line.Checks.length + " 次 · 最近一次" + line.Checks[0].State}
        >
          <small>
            仅保留本机最近 500
            次抽查。未完成包括协议、网络错误或输出截断。抽查按供应商汇总，无账号归属。
          </small>
          <div className="offlineTable" style={{ maxHeight: 300 }}>
            <table>
              <thead>
                <tr>
                  {["检查项", "时间", "时段", "耗时", "结果"].map((x) => (
                    <th key={x}>{x}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {line.Checks.map((x, i) => (
                  <tr key={i}>
                    <td>
                      {x.Kind} v{x.Version}
                    </td>
                    <td>{new Date(x.At).toLocaleString()}</td>
                    <td>{x.At >= from ? "本期" : "上期"}</td>
                    <td>{x.MS} ms</td>
                    <td>{x.State}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </Disclosure>
      )}
      {request && (
        <Request
          snapshot={snapshot}
          id={request}
          close={() => open("")}
          name={name}
        />
      )}
    </article>
  );
}
