import { useState } from "react";
import { Layers } from "lucide-react";
import { SessionSample } from "./SessionFindings";
import { buckets } from "./contextShape";
import {
  composition,
  coverage,
  jsonSize,
  repeatedSummary,
  type ContextReport,
} from "./contextMetrics";
import "./styles/contextProfile.css";

const views = [
  ["Total", "会话累计"],
  ["Peak", "单次峰值"],
  ["Latest", "最近有记录的一次"],
] as const;
type View = (typeof views)[number][0];

export function ContextProfile({
  profile,
  ...scope
}: {
  profile?: ContextReport | null;
  session: string;
  snapshot: number;
}) {
  const [view, select] = useState<View>("Total");
  const charts = {
    Total: profile?.Measured ? composition(profile.Total) : undefined,
    Peak: composition(profile?.Peak?.Shape),
    Latest: composition(profile?.Latest?.Shape),
  };
  const current = charts[view] ? view : "Total";
  const chart = charts[current];
  const sample = current === "Total" ? null : profile?.[current];
  const repeats = profile?.Repeated?.slice(0, 3);
  return (
    <section className="contextProfile" aria-label="上下文分析">
      <div className="row">
        <h2>
          <Layers aria-hidden />
          上下文分析
        </h2>
        {profile && <small>{coverage(profile)}</small>}
      </div>
      {chart ? (
        <>
          <div
            className="row segments"
            role="group"
            aria-label="选择入口 JSON 统计范围"
          >
            {views.map(([key, label]) => (
              <button
                key={key}
                type="button"
                aria-pressed={key === current}
                disabled={!charts[key]}
                onClick={() => select(key)}
              >
                {label}
                <strong>
                  {charts[key] ? jsonSize(charts[key].total) : "未知"}
                </strong>
              </button>
            ))}
          </div>
          <div className="row contextLeader">
            <b className="grow" role="status">
              {chart.leaders.map(({ key }) => buckets[key]).join("、")}
              {chart.leaders.length > 1 ? "并列最高，各占 " : "占比最高 · "}
              {chart.leaders[0].percent}
            </b>
            {sample?.ID && (
              <SessionSample key={sample.ID} {...scope} id={sample.ID}>
                {current === "Peak" ? "查看峰值请求" : "查看最近记录"}
              </SessionSample>
            )}
          </div>
          <div className="contextBar" aria-hidden>
            {chart.rows.map(({ key, bytes }) => (
              <i key={key} data-part={key} style={{ flexGrow: bytes }} />
            ))}
          </div>
          <div className="contextLegend">
            {chart.rows.map(({ key, percent }) => (
              <span key={key}>
                <i data-part={key} />
                {buckets[key]} {percent}
              </span>
            ))}
          </div>
          <small>
            按入口 JSON
            字节统计。历史消息每次随请求发送都会计入累计值。字节数不能换算为
            Token 或可节省金额。
          </small>
        </>
      ) : (
        <small>
          没有可统计的入口 JSON 结构。早期请求或超过 2 MiB 的请求可能未记录。
        </small>
      )}
      {profile && (chart || profile.RepeatCount > 0 || profile.Partial) && (
        <details className="sessionFindings">
          <summary>核对明细 · {repeatedSummary(profile)}</summary>
          {chart && (
            <dl className="contextParts">
              {chart.rows.map(({ key, bytes }) => (
                <div key={key}>
                  <dt>
                    <i data-part={key} />
                    {buckets[key]}
                  </dt>
                  <dd>{bytes.toLocaleString()} 字节</dd>
                </div>
              ))}
              <div>
                <dt>{views.find(([key]) => key === current)?.[1]}</dt>
                <dd>{chart.total.toLocaleString()} 字节</dd>
              </div>
            </dl>
          )}
          {profile.Legacy > 0 && (
            <small>
              有 {profile.Legacy.toLocaleString()}{" "}
              次请求沿用旧分类，命令和补丁结果可能计入消息。
            </small>
          )}
          {profile.RepeatCount > 0 && (
            <small>
              调用编号和结果摘要均相同时，从第二次携带起按请求计次。历史消息也会带回结果，无法据此判断重复执行。
              {profile.UnknownRepeats > 0 &&
                "其中 " +
                  profile.UnknownRepeats.toLocaleString() +
                  " 次大小未知，未计入体积。"}
            </small>
          )}
          {profile.Partial && (
            <small>
              部分工具结果未完整记录，最多跟踪一万种调用编号与结果摘要组合。
            </small>
          )}
          {!!repeats?.length && <b>会话内重复携带体积前 {repeats.length} 项</b>}
          {repeats?.map((item, index) => (
            <div className="row" key={index}>
              <div className="grow">
                <b>
                  <bdi>
                    {item.Name && item.Name !== "unknown"
                      ? item.Name
                      : "工具名未知"}
                  </bdi>
                </b>
                <small>
                  单份 {jsonSize(item.Bytes)} · 再次携带{" "}
                  {item.Repeats.toLocaleString()} 次 · 共{" "}
                  {jsonSize(item.RepeatedBytes)}
                </small>
              </div>
              <div className="spendLinks">
                {item.FirstID && (
                  <SessionSample {...scope} id={item.FirstID}>
                    首次携带
                  </SessionSample>
                )}
                {item.RepeatID && (
                  <SessionSample {...scope} id={item.RepeatID}>
                    最近携带
                  </SessionSample>
                )}
              </div>
            </div>
          ))}
        </details>
      )}
    </section>
  );
}
