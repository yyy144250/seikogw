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
type Counts = Pick<Period, "Requests" | "Success" | "Sample">;
type Group = {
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
  Common: number;
  Total: number;
  Overflow: boolean;
  Groups: Group[];
  Samples: string[] | null;
  Previous: Period;
  Current: Period;
};

type Open = (id: string) => void;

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
