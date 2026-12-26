import { useRef, useState, type ReactNode } from "react";
import { changeHint } from "./sessionSpend";
import { fmt } from "./activity";
import { api } from "./desktop";
import { sessionSample } from "./sessionCenter";
import { RequestDetail } from "./RequestDetail";
import type { Call } from "./history";
import "./styles/sessionFindings.css";

type Scope = { session: string; snapshot: number };
export type SessionFinding = {
  Kind: "failed_usage" | "auxiliary" | "input_growth" | "cache_drop";
  ID: string;
  PreviousID: string;
  Part: string;
  DeltaBytes: number;
  Hits: number;
  Samples: number;
  Before: number;
  After: number;
  BeforeRate: number;
  AfterRate: number;
};

export function SessionSample({
  session,
  snapshot,
  id,
  children,
  secondary,
}: Scope & { id: string; children?: ReactNode; secondary?: boolean }) {
  const [row, open] = useState<Call>();
  const [status, note] = useState("");
  const reading = useRef(false);
  return (
    <>
      <button
        className="sampleLink"
        aria-busy={status === "读取中"}
        onClick={async (e) => {
          if (reading.current) return;
          e.currentTarget.focus({ preventScroll: true });
          reading.current = true;
          note("读取中");
          try {
            const r = await sessionSample(
              (q) => api().Activity(q),
              session,
              snapshot,
              id,
            );
            note("");
            open(r);
          } catch {
            note("暂时无法读取这条记录，请重试或关闭面板后刷新。");
          } finally {
            reading.current = false;
          }
        }}
      >
        {children || "查看请求"}
      </button>
      {status && <small role="status">{status}</small>}
      {row && (
        <RequestDetail
          secondary={secondary}
          row={row}
          close={() => open(undefined)}
        />
      )}
    </>
  );
}

function describe(f: SessionFinding) {
  switch (f.Kind) {
    case "failed_usage":
      return [
        f.Hits + " / " + f.Samples + " 条失败或受限请求仍有计量",
        "样本上报 " + fmt(f.After) + " tok，是否扣费需核对账单。",
      ];
    case "auxiliary":
      return [
        f.Hits + " / " + f.Samples + " 次请求带辅助用途标记",
        "包括标题、描述、提示词建议、安全或审批检查、压缩与记忆整理。可能由客户端自动发起。",
      ];
    case "input_growth":
      return [
        f.Hits + " / " + f.Samples + " 对可比请求输入翻倍且增加至少 1,024 tok",
        "样本 " +
          fmt(f.Before) +
          " → " +
          fmt(f.After) +
          " tok。" +
          changeHint(f.Part, f.DeltaBytes, false),
      ];
    case "cache_drop":
      return [
        f.Hits +
          " / " +
          f.Samples +
          " 对相近输入的缓存读取占比下降至少 25 个百分点",
        "样本 " +
          (f.BeforeRate * 100).toFixed(1) +
          "% → " +
          (f.AfterRate * 100).toFixed(1) +
          "%。" +
          changeHint(f.Part, f.DeltaBytes, true),
      ];
  }
}

export function SessionFindings({
  findings,
  pairs,
  cacheFocus,
  ...scope
}: Scope & { findings: SessionFinding[]; pairs: number; cacheFocus: boolean }) {
  return (
    <details className="sessionFindings">
      <summary>
        {findings.length
          ? "其他观察 · " + findings.length + " 项"
          : "相邻请求核对规则"}
      </summary>
      {findings.map((f) => {
        const [fact, hint] = describe(f);
        return (
          <div className="row" key={f.Kind}>
            <div className="grow">
              <span>{fact}</span>
              <small>{hint}</small>
            </div>
            {f.PreviousID && (
              <SessionSample {...scope} id={f.PreviousID}>
                查看前一条
              </SessionSample>
            )}
            <SessionSample {...scope} id={f.ID} />
          </div>
        );
      })}
      <small>
        {pairs
          ? "有 " + fmt(pairs) + " 对相邻请求可比较输入。"
          : "缺少可比的相邻请求，暂不判断输入或缓存变化。"}
        仅比较账号、模型、用途和协议一致，时间不重叠且保留上下文结构的成功请求。
        {(cacheFocus || findings.some((f) => f.Kind === "cache_drop")) &&
          "缓存比较还要求两次输入均至少 1,000 tok、相差不超过前次的 20%，且均有有效上报。"}
      </small>
    </details>
  );
}
