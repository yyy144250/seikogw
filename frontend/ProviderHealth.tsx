import { useState, useMemo } from "react";
import { BookOpen, RefreshCw, CircleAlert } from "lucide-react";
import { useView, useReport } from "./Explore";
import { api } from "./desktop";
import { Disclosure } from "./Disclosure";
import { HealthDetail } from "./HealthDetail";
import {
  rate,
  chooseModels,
  warnings,
  outputGap,
  type HealthLine,
} from "./health";
import "./styles/health.css";

function Method() {
  return (
    <Disclosure icon={BookOpen} title="统计口径与提醒条件">
      <p>
        按最终供应商、目标模型名和账号标识分组。每条请求只归属最终线路，包括此前其他账号的尝试。排除本地快照、中转、未选路记录。正常完成、明确失败和未确认共用同一分母，另列客户端取消及生成限制。旧记录缺少流式标记，沿用历史口径。正常完成也可能是请求调用工具，不能证明任务已完成。
      </p>
      <p>
        首段 P50 和 P95
        只计有首段时间的正常完成请求，包含重试和网络耗时，非流式可能计到完整回复。有效输出速度用上报输出
        Token
        总和除以对应请求总时长，含首段等待。输出均值和速度均排除计量矛盾，速度另排除缺失耗时。用量上报率以正常完成为分母，缓存读取上报率以其中已计量为分母，明确报告零也算上报。
      </p>
      <p>
        流式样本限有完成、失败、未完成或缺少结束标记的记录。缺少结束事件只表示可能中断。限流只计最终
        429。额外尝试按跟踪记录分成重试、协议回退与未分类。档位差异只统计入口明确指定且逐次出站均可核对的请求，不代表模型内部计算量。
      </p>
      <p>
        对照期各有至少 20 个对应样本时，完成率下降至少 10
        个百分点、缺少结束比例上升至少 5 个百分点、计量或缓存上报率下降至少 20
        个百分点、首段 P95 翻倍且增加至少 500 ms
        会提示复核。相同模型的两家供应商各有至少 20
        个有效样本，输出均值相差至少一倍且差值达到 512 Token
        时提示检查任务构成。同一题目同一版本两期各完成至少 5
        次，抽查通过率下降至少 20 个百分点时提示。
      </p>
      <p>
        模型标识差异可能来自版本别名。文本偏高指本地 o200k_base 参考至少 1,024
        Token，且上报超出至少 50% 和 1,024
        Token。分词和隐藏指令会影响结果。异常信号需要核对原始记录，不能据此判断模型真伪。
      </p>
    </Disclosure>
  );
}

export function ProviderHealth({ names }: { names: Map<number, string> }) {
  const [days, period] = useView("health.days", 7),
    [model, pick] = useView("health.model", ""),
    [provider, select] = useView<number | undefined>(
      "health.provider",
      undefined,
    ),
    [rev, reload] = useState(0);
  const { data: report, notice } = useReport([days, rev], () =>
    api().ProviderHealth(days),
  );
  const groups = useMemo(() => chooseModels(report?.Lines ?? []), [report]);
  const alerts = useMemo(
    () =>
      new Map(
        (report?.Lines ?? []).map((l) => [l, warnings(l, report?.From ?? 0)]),
      ),
    [report],
  );
  const flags = groups.filter(
    ([, list]) => list.some((l) => alerts.get(l)?.length) || outputGap(list),
  );
  const [id, lines] = groups.find(([id]) => id === model) ??
    groups[0] ?? ["", [] as HealthLine[]];
  const providers = lines
    .slice()
    .sort((a, b) => b.Current.Requests - a.Current.Requests);
  const selected =
    providers.find((l) => l.Provider === provider) ?? providers[0];
  const name = (line: HealthLine) =>
    names.get(line.Provider) || "供应商 #" + line.Provider;
  const gap = outputGap(lines);
  function choose(id: string) {
    pick(id);
    select(undefined);
  }
  return (
    <div className="quality">
      <article className="runPanel">
        <div className="row">
          <h2 className="grow">线路对比</h2>
          <div className="sources">
            {[1, 7, 30].map((d) => (
              <button
                key={d}
                onClick={() => period(d)}
                aria-pressed={days === d}
              >
                {d === 1 ? "24 小时" : d + " 天"}
              </button>
            ))}
          </div>
          <button
            aria-label="刷新健康报告"
            title="重新读取本机记录"

            onClick={() => reload((n) => n + 1)}
          >
            <RefreshCw size={16} />
          </button>
        </div>
        {!report ? (
          notice
        ) : (
          <>
            <small>
              {new Date(report.From).toLocaleString()} 至{" "}
              {new Date(report.Until).toLocaleString()} · 对照此前等长时段 ·
              两期跳过 {report.Skipped} 条（含取消） · 只读本机记录
            </small>
            {report.AssessmentWarning && (
              <p role="alert">{report.AssessmentWarning}</p>
            )}
            {selected ? (
              <>
                <div className="row">
                  <label htmlFor="health-model">目标模型</label>
                  <select
                    id="health-model"
                    className="grow"
                    value={id}
                    onChange={(e) => choose(e.target.value)}
                  >
                    {groups.map(([id, list]) => (
                      <option key={id} value={id}>
                        {id} · {list.length} 家供应商
                      </option>
                    ))}
                  </select>
                  {flags.length > 0 && (
                    <select
                      aria-label="切换至需要复核的模型"
                      value=""
                      onChange={(e) => choose(e.target.value)}
                    >
                      <option value="" disabled>
                        需复核 · {flags.length} 个模型
                      </option>
                      {flags.map(([id]) => (
                        <option value={id} key={id}>
                          {id}
                        </option>
                      ))}
                    </select>
                  )}
                </div>
                {gap && (
                  <div className="qualityAlert">
                    <CircleAlert />{" "}
                    <span>
                      {name(gap.high)} 和 {name(gap.low)}{" "}
                      的平均上报输出相差较大。请先核对任务类型、输出限制和计量覆盖。
                    </span>
                  </div>
                )}
                <div className="qualityRoutes">
                  <div className="qualityRoute" aria-hidden="true">
                    <span>选择供应商</span>
                    <span>请求量</span>
                    <span>完成率</span>
                    <span>首段 P95</span>
                    <span>有效速度</span>
                    <span>平均输出</span>
                  </div>
                  {providers.map((l) => {
                    const m = l.Current;
                    const count = alerts.get(l)?.length;
                    return (
                      <button
                        key={l.Provider}
                        className="qualityRoute"
                        aria-pressed={selected === l}
                        onClick={() => select(l.Provider)}
                      >
                        <div>
                          {name(l)}
                          <small>
                            {count
                              ? count + " 个变化待核对"
                              : (l.Accounts?.length ?? 0) + " 个账号分组"}
                          </small>
                        </div>
                        <span>
                          {m.Requests}
                          <small>有效请求</small>
                        </span>
                        <span>
                          {rate(m.Success, m.Requests)}
                          <small>{m.Success} 次</small>
                        </span>
                        <span>
                          {m.FirstSamples ? Math.round(m.P95) + " ms" : "—"}
                          <small>{m.FirstSamples} 条</small>
                        </span>
                        <span>
                          {m.SpeedSamples ? m.OutputRate.toFixed(1) : "—"}
                          <small>Token/s · {m.SpeedSamples} 条</small>
                        </span>
                        <span>
                          {m.OutputSamples ? Math.round(m.MeanOutput) : "—"}
                          <small>Token · {m.OutputSamples} 条</small>
                        </span>
                      </button>
                    );
                  })}
                </div>
                <small>
                  有效请求不含取消和生成限制。点选一行，查看账号、趋势和请求证据。不主动探测或切换线路。
                </small>
              </>
            ) : (
              <p>
                这两个时段内没有可统计的上游请求。请尝试更长时段，或在日常使用网关后刷新。
              </p>
            )}
          </>
        )}
      </article>
      {report && selected && (
        <HealthDetail
          key={JSON.stringify([id, selected.Provider])}
          line={selected}
          name={name(selected)}
          snapshot={report.Snapshot}
          from={report.From}
          until={report.Until}
        />
      )}
      <Method />
    </div>
  );
}
