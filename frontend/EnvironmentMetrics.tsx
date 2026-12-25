import { ChevronRight } from "lucide-react";
import { useState } from "react";
import { api } from "./desktop";
import { Sample, useReport } from "./Explore";
import { fmt, usd } from "./activity";
import { ratio, type Usage } from "./usageFacts";
import type { Baseline } from "./Baselines";

type Period = {
  From: number;
  Until: number;
  Data: Usage & {
    FirstSamples: number;
    P50: number;
    P95: number;
    Normal: number;
    Samples: string[];
  };
  TotalMS: number;
  Timed: number;
  CacheInput: number;
  CacheRead: number;
  EntryRequests: number;
  FallbackSamples: number;
  FallbackCalls: number;
  Attempts: number;
};
export type Metrics = {
  Base: Period;
  Selected: Period;
  Notes: string[] | null;
};
const millis = (v: number) => Math.round(v).toLocaleString() + " ms";
const date = (n: number) => new Date(n).toLocaleString();
function values(w: Period) {
  const v = w.Data,
    active = v.Requests - v.Canceled;
  return {
    起止时间: date(w.From) + " – " + date(w.Until - 1),
    同入口请求: fmt(w.EntryRequests) + " 条",
    协议回退:
      ratio(w.FallbackCalls, w.FallbackSamples) +
      " · " +
      fmt(w.FallbackCalls) +
      " / " +
      fmt(w.FallbackSamples) +
      " · 未知 " +
      fmt(w.EntryRequests - w.FallbackSamples),
    其余指标样本:
      fmt(v.Requests) + " 条 · 排除 " + fmt(w.EntryRequests - v.Requests) + " 条",
    上游尝试: fmt(w.Attempts) + " 次",
    "首段 P50 / P95":
      (v.FirstSamples ? millis(v.P50) : "—") +
      " / " +
      (v.FirstSamples >= 20 ? millis(v.P95) : "—") +
      " · " +
      v.FirstSamples +
      " 条",
    平均总耗时: w.Timed
      ? millis(w.TotalMS / w.Timed) + " · " + w.Timed + " 条"
      : "—",
    正常停止: ratio(v.Normal, active),
    "失败（含截断）": ratio(v.FailedCalls, active),
    未确认: ratio(active - v.Completed - v.FailedCalls, active),
    输出截断: ratio(v.Truncated, active),
    取消: ratio(v.Canceled, v.Requests),
    "缓存读取 / 输入": ratio(w.CacheRead, w.CacheInput),
    "已上报输入 / 输出": v.Known ? fmt(v.Input) + " / " + fmt(v.Output) : "—",
    计量覆盖: v.Known + " / " + v.Requests,
    平均已计价费用: v.Priced
      ? usd(v.Cost / v.Priced) + " · " + v.Priced + " 条"
      : "—",
  };
}
export function EnvironmentMetrics({
  baseline: b,
  request,
}: {
  baseline: Baseline;
  request: string;
}) {
  const [open, set] = useState(false);
  const { data: r, notice } = useReport(
    [b.ID, b.Request, request],
    () => api().BaselineMetrics(b.ID, b.Request, request),
    open,
  );
  const a = r && values(r.Base),
    c = r && values(r.Selected);
  return (
    <div>
      <button
        className="bare environmentExpand"
        aria-expanded={open}
        onClick={() => set(!open)}
      >
        <ChevronRight size={14} />
        {open ? "收起性能与计量" : "查看两侧的性能与计量"}
      </button>
      {open && notice}
      {open && r && a && c && (
        <>
          <div className="evidence">
            <b>自然使用样本 · 无法确定变化原因</b>
            <small>
              以两次请求为各自终点，各取最多 24
              小时等长、不重叠的同入口样本。项目、任务与输入长度可能不同。
            </small>
            <small>
              回退率按同入口中可核对的请求计算。其余指标排除与该侧选中请求的账号、出站模型、协议或回退等配置记录不同的请求。
            </small>
            {r.Notes?.map((note) => (
              <small key={note}>{note}</small>
            ))}
          </div>
          <div className="pair environmentHeader">
            <small>观察项</small>
            <b>基线窗口</b>
            <b>对照窗口</b>
          </div>
          {(Object.keys(a) as (keyof typeof a)[]).map((key) => (
            <div className="pair" key={key}>
              <small>{key}</small>
              <span>{a[key]}</span>
              <span>{c[key]}</span>
            </div>
          ))}
          <small>
            响应耗时与停止、失败、截断、未确认比例排除取消。缓存比例仅计算有有效读取计数的输入。—
            表示没有足够证据。
          </small>
          {[r.Base, r.Selected].map((w, i) => (
            <div key={i} className="row">
              <small>{i ? "对照" : "基线"}样本</small>
              {w.Data.Samples.map((id) => (
                <Sample key={id} id={id} />
              ))}
            </div>
          ))}
        </>
      )}
    </div>
  );
}
