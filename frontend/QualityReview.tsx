import { Brief } from "./Brief";
import {
  points,
  qualityLabels,
  signalValues,
  type Signals,
} from "./qualityEvidence";
import { useState } from "react";
import { clientName } from "./activity";
import { api } from "./desktop";
import { useReport } from "./Explore";
import { rate } from "./health";
import { purposeName } from "./purpose";
import "./styles/qualityReview.css";

export type QualityQuery = {
  From: number;
  Until: number;
  Snapshot: number;
  Provider: number;
  Model: string;
  SourceKind: string;
  AccountRef: string;
  SingleAccount: boolean;
};
type Period = {
  Adjusted: number;
  Requests: number;
  Success: number;
  Matched: number;
  MatchedSuccess: number;
  Excluded: number;
  Unknown: number;
  Unverified: number;
  Unmatched: number;
  Sample: string;
};
type Counts = Pick<Period, "Requests" | "Success" | "Sample"> & {
  Signals: Signals;
};
type Group = {
  Weight: number;
  Client: string;
  Entry: string;
  Path: string;
  Purpose: string;
  Device: string;
  Stream: string;
  Inbound: string;
  Limit: string;
  Source: string;
  Account: string;
  Launcher: string;
  Expected: string;
  Builtin: boolean;
  Window: number;
  Previous: Counts;
  Current: Counts;
};
export type QualityReport = {
  Verdict: keyof typeof qualityLabels;
  RateChange: number;
  MixChange: number;
  Common: number;
  Total: number;
  Overflow: boolean;
  Groups: Group[];
  Samples: string[] | null;
  Previous: Period;
  Current: Period;
};

type Open = (id: string) => void;

function Observations({ group: g }: { group: Group }) {
  const before = signalValues(g.Previous.Signals),
    after = signalValues(g.Current.Signals);
  const fields = (Object.keys(before) as (keyof typeof before)[]).filter(
    (k) => before[k] !== "—" || after[k] !== "—",
  );
  if (!fields.length) return <small>本组缺少可核实的协议或计量字段。</small>;
  return (
    <>
      <table className="qualityTable">
        <thead>
          <tr>
            <th>本组观察</th>
            <th>上期</th>
            <th>本期</th>
          </tr>
        </thead>
        <tbody>
          {fields.map((k) => (
            <tr key={k}>
              <th scope="row">{k}</th>
              <td>{before[k]}</td>
              <td>{after[k]}</td>
            </tr>
          ))}
        </tbody>
      </table>
      <small>
        分母取各自可核实的请求数。首段均值限有耗时且正常完成的请求，工具省略限记录到工具定义或省略的请求。标识差异可能来自版本别名。计量疑点含失败时收到的矛盾或文本偏高。
      </small>
    </>
  );
}

function EntryPair({
  group: g,
  snapshot,
  open,
}: {
  group: Group;
  snapshot: number;
  open: Open;
}) {
  const [expanded, toggle] = useState(false);
  const before = g.Previous.Sample,
    after = g.Current.Sample;
  const { data, notice } = useReport(
    [before, after, snapshot],
    () => api().QualityDifference(before, after, snapshot),
    expanded && !!before && !!after,
  );
  const setting = (v: string) => (v === "unset" ? "未指定" : v);
  return (
    <>
      <tr>
        <th scope="row">
          <button
            aria-expanded={expanded}
            className="bare"
            onClick={() => toggle(!expanded)}
          >
            {purposeName(g.Purpose)} · {clientName(g.Client)}{" "}
            {expanded ? "▴" : "▾"}
          </button>
          <small>
            {g.Entry} · {g.Account || "账号未核实"}
          </small>
        </th>
        {[g.Previous, g.Current].map((n, i) => (
          <td key={i}>
            {n.Requests ? (
              <button
                className="bare"
                title="查看请求样本"
                onClick={() => open(n.Sample)}
              >
                {rate(n.Success, n.Requests)} ↗
                <small>
                  {n.Success} / {n.Requests}
                </small>
              </button>
            ) : (
              "—"
            )}
          </td>
        ))}
      </tr>
      {expanded && (
        <tr>
          <td colSpan={3} className="qualityPair">
            <b>入口条件</b> · {g.Path} · {g.Stream} · 档位 {setting(g.Inbound)}{" "}
            · 输出上限 {setting(g.Limit)}
            <small>
              {g.Source} · {g.Device || "本机"}
              {g.Builtin && " · 内置入口"}
              {g.Launcher && " · 启动器 " + g.Launcher.slice(0, 8)}
              {g.Expected && " · 预期 " + g.Expected}
              {!!g.Window && " · 窗口 " + g.Window}
            </small>
            {g.Weight > 0 && <small>两期统一权重 {rate(g.Weight, 1)}</small>}
            <Observations group={g} />
            {before &&
              after &&
              (data ? (
                <>
                  <small>
                    两条样本对照 · {data.Changes} 项变化，{data.Gaps} 项未核实
                  </small>
                  {data.Fields.filter((f) => f.State === "changed").map((f) => (
                    <div key={f.Label}>
                      {f.Label} · {f.Before} → {f.After}
                    </div>
                  ))}
                </>
              ) : (
                notice
              ))}
          </td>
        </tr>
      )}
    </>
  );
}

function Comparison({
  report: r,
  query,
  open,
}: {
  report: QualityReport;
  query: QualityQuery;
  open: Open;
}) {
  const pair = [r.Previous, r.Current];
  return (
    <>
      <small>
        上期 {new Date(2 * query.From - query.Until).toLocaleString()} 至{" "}
        {new Date(query.From).toLocaleString()}，本期至{" "}
        {new Date(query.Until).toLocaleString()}。点击完成率查看请求样本。
      </small>
      <div className="completionReview">
        <b>{qualityLabels[r.Verdict]}</b>
        {r.Common > 0 && (
          <>
            <div>
              共有组实际完成率{" "}
              {rate(r.Previous.MatchedSuccess, r.Previous.Matched)} →{" "}
              {rate(r.Current.MatchedSuccess, r.Current.Matched)} · 同权重{" "}
              {rate(r.Previous.Adjusted, 1)} → {rate(r.Current.Adjusted, 1)}
            </div>
            <div>
              流量构成 {points(r.MixChange)} · 同组变化 {points(r.RateChange)}
            </div>
          </>
        )}
        <small>
          拆分只解释共有组，未匹配和未知请求仅计入整体。协议完成无法证明答案质量。
        </small>
        <details>
          <summary>计算公式与样本要求</summary>
          <p>
            每期在共有组内计算各组请求占比。每组统一权重为两期占比的平均值。同权重完成率
            = 各组完成率 × 统一权重后求和。
          </p>
          <p>
            同组变化 = 本期同权重完成率 − 上期同权重完成率。流量构成变化 =
            各组占比变化 ×
            该组两期完成率平均值后求和。两项之和等于共有组实际完成率变化，显示值可能有舍入差。
          </p>
          <p>
            两期匹配各至少 20 条、覆盖各至少 80%、每个共有组每期至少 5
            条且分组完整时，单项负向变化达到 10
            个百分点才提示。样本有差异，不能据此认定原因。
          </p>
        </details>
      </div>
      <table className="qualityTable">
        <thead>
          <tr>
            <th>复核范围</th>
            <th>上期</th>
            <th>本期</th>
          </tr>
        </thead>
        <tbody>
          <tr>
            <th scope="row">整体完成率</th>
            {pair.map((p, i) => (
              <td key={i}>
                {rate(p.Success, p.Requests)}
                <small>
                  {p.Success} / {p.Requests}
                </small>
              </td>
            ))}
          </tr>
          <tr>
            <th scope="row">共有组覆盖</th>
            {pair.map((p, i) => (
              <td key={i}>
                {rate(p.Matched, p.Requests)}
                <small>
                  {p.Matched} / {p.Requests}
                </small>
              </td>
            ))}
          </tr>
          <tr>
            <th scope="row">未匹配 / 条件未知</th>
            {pair.map((p, i) => (
              <td key={i}>
                {p.Unmatched} / {p.Unknown}
              </td>
            ))}
          </tr>
          <tr>
            <th scope="row">另排除取消及受限</th>
            {pair.map((p, i) => (
              <td key={i}>{p.Excluded}</td>
            ))}
          </tr>
        </tbody>
      </table>
      {pair.some((p) => p.Unverified > 0) && (
        <small>
          账号未核实 · 上期 {r.Previous.Unverified} 次，本期{" "}
          {r.Current.Unverified}{" "}
          次。原生订阅仅在入口层观察，不能确认是同一账号。
        </small>
      )}
      <small>
        共有 {r.Common} 组，合计 {r.Total}{" "}
        组。入口条件包括客户端、用途、设备、入口模型、协议、流式选择、推理档位、输出上限、启动配置和来源。协议回退、出站档位和返回结果留作观察。
      </small>
      {r.Overflow && (
        <p role="status">
          分组超过 4,096 组，超出部分归入未匹配。请缩短时间范围。
        </p>
      )}
      {r.Groups.length > 0 ? (
        <div className="qualityGroups">
          <table className="qualityTable">
            <thead>
              <tr>
                <th>展开核对入口</th>
                <th>上期完成</th>
                <th>本期完成</th>
              </tr>
            </thead>
            <tbody>
              {r.Groups.map((g) => (
                <EntryPair
                  key={g.Current.Sample || g.Previous.Sample}
                  group={g}
                  snapshot={query.Snapshot}
                  open={open}
                />
              ))}
            </tbody>
          </table>
        </div>
      ) : (
        <p>
          缺少可分组的入口证据。请查看原始请求，或用后续正常使用时产生的新记录复核。
        </p>
      )}
      {r.Total > r.Groups.length && (
        <small>
          仅展示前 {r.Groups.length}{" "}
          组，优先列出两期样本都较多的组。统计包含全部已分组请求。
        </small>
      )}
    </>
  );
}

export function QualityReview({
  query,
  open,
}: {
  query: QualityQuery;
  open: Open;
}) {
  const [expanded, toggle] = useState(false);
  const { data, notice } = useReport(
    query,
    () => api().QualityReview(query),
    expanded,
  );
  return (
    <section className="qualityReview">
      <div className="row">
        <button aria-expanded={expanded} onClick={() => toggle(!expanded)}>
          同条件复核 {expanded ? "▴" : "▾"}
        </button>
        <small className="grow">用两期已存请求核对构成和结果</small>
        {expanded && data && (
          <Brief
            source={{
              Kind: "quality",
              From: query.From,
              Until: query.Until,
              Snapshot: query.Snapshot,
              Provider: query.Provider,
              Model: query.Model,
              Account: query.AccountRef,
              SourceKind: query.SourceKind,
              SingleAccount: query.SingleAccount,
            }}
          />
        )}
      </div>
      {expanded &&
        (data ? (
          <Comparison report={data} query={query} open={open} />
        ) : (
          notice
        ))}
    </section>
  );
}
