import { useContext, useState } from "react";
import { History, Layers, ArrowRight } from "lucide-react";
import { Navigate } from "./Advice";
import { Disclosure } from "./Disclosure";
import { Page } from "./navigation";
import { api } from "./desktop";
import { selectView, useReport } from "./Explore";
import { SessionLink } from "./SessionLink";
import { when } from "./usageFacts";
import { jsonSize } from "./contextMetrics";
import { targetLabel } from "./contextCoach";
import {
  growthLabel,
  followupState,
  healthQuery,
  type Selection,
  type ContextExample,
} from "./projectHealth";
import type { Query } from "./activity";

type Props = { q: Selection; open: (query: Query) => void; requests: number };
export function ProjectEvidence(props: Props) {
  const [context, read] = useState(false);
  const [checks, watch] = useState(false);
  return (
    <div className="projectEvidence">
      <Disclosure
        className="healthCasesContext"
        icon={Layers}
        title="上下文线索"
        meta="本期 · 按会话"
        onExpand={read}
      >
        {context && <ContextEvidence {...props} />}
      </Disclosure>
      <Disclosure
        className="healthFollowups"
        icon={History}
        title="调整后还有改善吗"
        meta="跨日复查"
        onExpand={watch}
      >
        {checks && <Followups id={props.q.Key} />}
      </Disclosure>
    </div>
  );
}

function headline(item: ContextExample) {
  const part = targetLabel(item.Target) || "所选部分";
  switch (item.Kind) {
    case "carry":
      return (
        "同一份工具结果又带了 " + item.Count + " 次，共 " + jsonSize(item.Bytes)
      );
    case "recurring":
      return (
        item.Requests + " 次中有 " + item.Count + " 次" + part + "占一半以上"
      );
    case "spike":
      return (
        "请求增大 " + jsonSize(item.Bytes) + " · " + growthLabel(item.State)
      );
  }
}

function ContextEvidence({ q, open, requests }: Props) {
  const [all, showAll] = useState(false);
  const { data: r, notice } = useReport([q], () => api().ProjectContext(q));
  if (!r) return notice;
  if (r.Requests + r.MissingSession !== requests)
    return <p role="status">项目关联已改变，请先刷新。</p>;
  if (!r.Sessions)
    return (
      <p>{requests ? "本期请求没有可核对的会话标识。" : "本期没有请求。"}</p>
    );
  const distinct = r.Examples.filter(
    (item, i, examples) =>
      i === examples.findIndex((other) => headline(other) === headline(item)),
  );
  const duplicates = r.Examples.length - distinct.length;
  return (
    <div className="scopeEvidence">
      <b>
        {r.Sessions} 段会话中，{r.Advised} 段值得复查
      </b>
      <small>
        重复携带 {r.Carry} · 突然增长 {r.Spike} · 持续偏大 {r.Recurring}
        。同一会话可能出现多种情况。
      </small>
      {(all ? r.Examples : distinct).map((item) => (
        <div className="row projectExample" key={item.RequestID}>
          <div className="grow">
            <b>{headline(item)}</b>
            <small>
              最近请求 {when(item.At)} · {item.Partial ? "部分会话" : "本期"} ·{" "}
              {item.Requests} 次请求
            </small>
          </div>
          <button
            className="bare"
            onClick={() =>
              open({ ...healthQuery(q, q.Key), ID: item.RequestID })
            }
          >
            核对请求
          </button>
          <SessionLink
            id={item.RequestID}
            snapshot={q.Snapshot}
            label="查看完整会话"
          />
        </div>
      ))}
      {duplicates > 0 && (
        <button
          className="bare"
          aria-expanded={all}
          onClick={() => showAll(!all)}
        >
          {all
            ? "收起相同提示"
            : "另有 " + duplicates + " 段会话出现相同提示，展开核对"}
        </button>
      )}
      <small>
        已归入会话的 {r.Requests} 次请求中，{r.Measured} 次有体积记录
        {r.Legacy ? "（含 " + r.Legacy + " 次旧版）" : ""}。
        {r.Invalid > 0 && "无效记录 " + r.Invalid + " 次。"}
        {r.MissingSession > 0 && "另有 " + r.MissingSession + " 次未识别会话。"}
        {r.PartialSessions > 0 && "完整会话可能包含其他日期或项目。"}
        {r.Advised > 5 && "只列最近 5 段。"}体积大不一定意味着浪费。
      </small>
    </div>
  );
}

function Followups({ id }: { id: string }) {
  const nav = useContext(Navigate);
  const { data, notice } = useReport([id], () => api().ProjectFollowups(id));
  if (!data) return notice;
  return (
    <div className="scopeEvidence">
      {data.Rows.length === 0 ? (
        <p>
          没有可展示的单项复查。去完整会话选择目标，点「开始跟踪」，继续在原会话工作。
        </p>
      ) : (
        <small>
          按每次请求的平均体积比较。标记前取最后 3 次，之后取最早 3
          次，再从首次复查次日起取最近 3 次。仅使用符合条件的普通请求。
        </small>
      )}
      {data.Rows.map((item) => (
        <div className="projectCheck" key={item.Key}>
          <div className="row">
            <div className="grow">
              <b>
                {item.Name || "会话 " + item.Key.slice(0, 8)} ·{" "}
                {targetLabel(item.Target)}
              </b>
              <small>
                {when(item.CutAt)} 开始 · {followupState(item)}
              </small>
            </div>
            {nav && (
              <button
                className="bare"
                onClick={() => {
                  selectView("session-request", { Key: item.Key });
                  nav(Page.sessions);
                }}
              >
                复查消耗 <ArrowRight />
              </button>
            )}
          </div>
          {item.State !== "changed" && (
            <div className="projectWindows">
              {[item.Before, item.After, item.Recent].map((w, i) => (
                <div key={i}>
                  <small>
                    {["调整前", "首次复查", "后续日期"][i]} · {w.Samples}/3
                  </small>
                  <b>{w.Samples ? jsonSize(Math.round(w.MeanBytes)) : "—"}</b>
                  <small>{w.LastAt ? when(w.LastAt) : "等待样本"}</small>
                </div>
              ))}
            </div>
          )}
          {item.Limited && (
            <small>原生订阅缺少账号标识，无法核实是否同一账号。</small>
          )}
        </div>
      ))}
      <small>
        按最新记录复查，不受上方日期限制。只列整段都归属本项目的会话，体积下降不代表费用减少。
        {data.Truncated &&
          "只检查最近 30 个候选标记，跳过超过 2,000 次请求的会话，最多列出 5 项。"}
      </small>
    </div>
  );
}
