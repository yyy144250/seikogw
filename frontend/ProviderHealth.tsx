import { useState, useEffect } from "react";
import { RefreshCw } from "lucide-react";
import { api } from "./desktop";
import { auditSignals } from "./anomaly";
import {
  rate,
  change,
  chooseModels,
  warnings,
  type HealthReport,
  type Metrics,
} from "./health";

function MetricRows({ m, title }: { m: Metrics; title: string }) {
  return (
    <tr>
      <td>{title}</td>
      <td>
        {m.Success} / {m.Requests} · {rate(m.Success, m.Requests)}
        {!!m.GenerationLimited && <small>另有 {m.GenerationLimited} 次生成受限</small>}
        {!!m.Unconfirmed && <small>含 {m.Unconfirmed} 条未确认</small>}
      </td>
      <td>
        {m.FirstSamples
          ? Math.round(m.P50) + " / " + Math.round(m.P95) + " ms"
          : "—"}{" "}
        ({m.FirstSamples})
      </td>
      <td>
        {m.Retried} / {m.Limited}
      </td>
      <td>{rate(m.Measured, m.Success)}</td>
      <td>{m.NameSamples ? m.NameFlags + " / " + m.NameSamples : "—"}</td>
      <td>{m.TextSamples ? m.TextFlags + " / " + m.TextSamples : "—"}</td>
      <td>{m.UsageSamples ? m.UsageFlags + " / " + m.UsageSamples : "—"}</td>
    </tr>
  );
}
export function ProviderHealth({ names }: { names: Map<number, string> }) {
  const [days, period] = useState(7),
    [model, pick] = useState(""),
    [rev, reload] = useState(0);
  const [result, set] = useState<{
    key: string;
    report?: HealthReport;
    error?: string;
  }>();
  const key = days + "-" + rev;
  useEffect(() => {
    let active = true;
    api()
      .ProviderHealth(days)
      .then((report) => {
        if (active) set({ key, report });
      })
      .catch((e) => {
        if (active) set({ key, error: String(e) });
      });
    return () => {
      active = false;
    };
  }, [days, key]);
  const data = result?.key === key ? result : undefined;
  const report = data?.report;
  const groups = chooseModels(report?.Lines ?? []);
  const alerts = new Map(
    (report?.Lines ?? []).map((line) => [
      line,
      warnings(line, report?.From ?? 0),
    ]),
  );
  const flagged = groups.filter(([, list]) =>
    list.some((line) => alerts.get(line)?.length),
  );
  const selected = groups.find(([id]) => id === model) ?? groups[0];
  return (
    <>
      <article className="runPanel">
        <div className="row">
          <h2 className="grow">供应商健康报告</h2>
          {[1, 7, 30].map((d) => (
            <button key={d} onClick={() => period(d)} aria-pressed={days === d}>
              {d === 1 ? "24 小时" : d + " 天"}
            </button>
          ))}
          <button
            aria-label="刷新健康报告"
            disabled={!data}
            onClick={() => reload((n) => n + 1)}
          >
            <RefreshCw size={16} />
          </button>
        </div>
        {!report ? (
          <p role="status">{data?.error || "正在读取网关记录…"}</p>
        ) : (
          <>
            <small>
              {new Date(report.From).toLocaleString()} 至{" "}
              {new Date(report.Until).toLocaleString()} · 与此前等长时段对比 ·
              两期跳过 {report.Skipped} 条
            </small>
            {report.AssessmentWarning && (
              <p role="alert">{report.AssessmentWarning}</p>
            )}
            {flagged.length > 0 && (
              <div className="sources">
                <b>需关注</b>
                {flagged.map(([id, list]) => (
                  <button
                    key={id}
                    aria-pressed={selected?.[0] === id}
                    onClick={() => pick(id)}
                  >
                    {id} ·{" "}
                    {list.filter((line) => alerts.get(line)?.length).length} 家
                  </button>
                ))}
              </div>
            )}
            {selected ? (
              <div className="row">
                <label htmlFor="health-model">目标模型</label>
                <select
                  id="health-model"
                  className="grow"
                  value={selected[0]}
                  onChange={(e) => pick(e.target.value)}
                >
                  {groups.map(([id, list]) => (
                    <option key={id} value={id}>
                      {id} · {list.length} 家供应商
                    </option>
                  ))}
                </select>
              </div>
            ) : (
              <p>这两个时段内没有可统计的上游请求。</p>
            )}
            <details>
              <summary>样本与计算方式</summary>
              <p>
                两期各有至少 20 个有效样本时，成功率下降至少 10 个百分点，或首段
                P95 达到上期的 2 倍且增加至少 500
                ms，会提示复核。同一版本、同一题目两期各完成至少 5
                次且通过率下降至少 20
                个百分点时也会提示。样本不足时不提示，不自动切换线路。
              </p>
              <p>
                按最终路由的目标模型名精确分组。只计本机网关中有上游协议和目标的请求，跳过中转、取消和未选路记录。重试按最终线路记一次，429
                为最终限流响应。成功率分母含未确认、不含取消，旧记录沿用原口径。成功率反映请求结果，不能单独代表模型质量。
              </p>
              <p>
                首段耗时包含重试和网络开销，非流式请求可能计到完整回复。括号内为有效样本数。用量上报率以成功请求为分母。模型名差异和计量矛盾显示异常数与可核对样本数，缺失数据用
                — 表示。版本别名可能导致差异。文本偏高指本地 o200k_base 参考至少
                1,024 Token，且上报超出至少 50% 和 1,024
                Token。分词与隐藏指令会影响结果。
              </p>
            </details>
          </>
        )}
      </article>
      {selected?.[1].map((l) => {
        const a = l.Current,
          b = l.Previous;
        return (
          <article key={l.Provider} className="runPanel">
            <div className="row">
              <h2 className="grow">
                {names.get(l.Provider) || "供应商 #" + l.Provider}
              </h2>
              <span className="runNumbers">成功率变化 · {change(a, b)}</span>
            </div>
            {!!alerts.get(l)?.length && (
              <div role="status">
                {alerts.get(l)?.map((note) => (
                  <p key={note}>{note}</p>
                ))}
              </div>
            )}
            <div className="offlineTable">
              <table>
                <thead>
                  <tr>
                    {[
                      "时段",
                      "成功 / 请求",
                      "首段 P50 / P95",
                      "重试 / 429",
                      "用量上报率",
                      "模型名差异",
                      "文本偏高",
                      "计量矛盾",
                    ].map((h) => (
                      <th key={h}>{h}</th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  <MetricRows title="本期" m={a} />
                  <MetricRows title="上期" m={b} />
                </tbody>
              </table>
            </div>
            {!!l.Checks?.length && report && (
              <details>
                <summary>
                  质量抽查 · {l.Checks.length} 次 · 最近一次{l.Checks[0].State}
                </summary>
                <small>
                  仅保留本机最近 500
                  次抽查。未完成包括协议、网络错误或输出截断。单次结果无法证明模型身份。
                </small>
                <div className="offlineTable" style={{ maxHeight: 300 }}>
                  <table>
                    <thead>
                      <tr>
                        <th>检查项</th>
                        <th>时间</th>
                        <th>时段</th>
                        <th>耗时</th>
                        <th>结果</th>
                      </tr>
                    </thead>
                    <tbody>
                      {l.Checks.map((x, i) => (
                        <tr key={i}>
                          <td>
                            {x.Kind} v{x.Version}
                          </td>
                          <td>{new Date(x.At).toLocaleString()}</td>
                          <td>{x.At >= report.From ? "本期" : "上期"}</td>
                          <td>{x.MS} ms</td>
                          <td>{x.State}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </details>
            )}
            {!!l.Recent?.length && (
              <details>
                <summary>本期待核对记录 · 最近 {l.Recent.length} 条</summary>
                {l.Recent.map((e) => (
                  <div className="row key" key={e.ID}>
                    <div className="grow">
                      <b>
                        {e.Audit
                          ? auditSignals(e.Audit).join(" · ") || "请求未完成"
                          : "HTTP " + e.Status}
                      </b>
                      <small>
                        {new Date(e.At).toLocaleString()} · {e.ID}
                      </small>
                    </div>
                  </div>
                ))}
              </details>
            )}
          </article>
        );
      })}
    </>
  );
}
