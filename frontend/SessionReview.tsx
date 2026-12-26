import { ContextCoach } from "./ContextCoachPanel";
import { coachTips, quietCoach } from "./contextCoach";
import { jsonSize, type ContextReport } from "./contextMetrics";
import { ContextProfile } from "./ContextProfile";
import { CostCheckPanel } from "./CostCheckPanel";
import { CostFocus } from "./CostFocus";
import {
  contextTrial,
  type CostOpportunity,
  otherFindings,
} from "./costOpportunity";
import { SessionSpend } from "./SpendBreakdown";
import type { Spend, Carriage } from "./sessionSpend";
import { SessionHandoffs } from "./SessionHandoffs";
import { Brief } from "./Brief";
import {
  SessionFindings,
  SessionSample,
  type SessionFinding,
} from "./SessionFindings";
import { SessionBilling, type Billing } from "./SessionBilling";
import { SessionGroups, type SessionGroup } from "./SessionGroups";
import { useState } from "react";
import { FolderOpen } from "lucide-react";
import type { Activity } from "./activity";
import { fmt, usd } from "./activity";
import { api } from "./desktop";
import { useReport, Figures } from "./Explore";
import type { SessionSummary, HandoffReport } from "./sessionCenter";

export type SessionReport = {
  Context?: ContextReport;
  Opportunity?: CostOpportunity | null;
  Totals: Activity["Totals"];
  Billing: Billing;
  Handoffs: HandoffReport;
  Findings: SessionFinding[];
  ComparablePairs: number;
  Subscription: Activity["Totals"];
  Attempts: number;
  Failures: number;
  Unconfirmed: number;
  Unmetered: number;
  Unpriced: number;
  Groups: Record<string, SessionGroup[]>;
  FirstSamples: number;
  MeanFirst: number;
  Canceled: number;
  Protected: number;
  Linked: number;
  PeakID: string;
  PeakTokens: number;
  InputStart: number;
  InputEnd: number;
  Attribution: Spend[];
  Carriage: Carriage;
  Revision: string;
};

export function SessionReview({
  item,
  openGrowth,
  snapshot,
  close,
}: {
  item: SessionSummary;
  openGrowth?: boolean;
  snapshot: number;
  close: () => void;
}) {
  const { data, notice } = useReport([item.Key, snapshot], () =>
    api().SessionReview(item.Key, snapshot),
  );
  const [label, preview] = useState<string>();
  const [message, note] = useState("");
  const [busy, set] = useState(false);
  if (!data) return notice;
  const d = data,
    t = d.Totals;
  const tips = coachTips(d.Context, jsonSize);
  const focus = d.Opportunity ?? contextTrial(d.Context);
  const count = t.Requests - d.Protected;
  async function choose() {
    set(true);
    note("");
    try {
      const target = await api().PickSessionProject();
      if (target) preview(target);
    } catch {
      note("无法确认项目，请重新选择本机目录。");
    } finally {
      set(false);
    }
  }
  async function save() {
    if (label === undefined) return;
    set(true);
    note("");
    try {
      await api().LinkSession(item.Key, snapshot, d.Revision, label.slice(-12));
      close();
      window.dispatchEvent(new Event("project-updated"));
    } catch {
      note("无法更新项目关联。请关闭复盘，刷新会话后重新核对。");
    } finally {
      set(false);
    }
  }
  return (
    <section className="sessionReview">
      <div className="row">
        <b className="grow">消耗概览</b>
        <Brief source={{ Kind: "session", ID: item.Key, Snapshot: snapshot }} />
      </div>
      {d.Context && !tips.length && (
        <div className="row coachQuiet">
          <b>上下文优化助手</b>
          <span className="grow">{quietCoach(d.Context)}</span>
        </div>
      )}
      {d.Context && tips.length > 0 && (
        <ContextCoach
          key={item.Key + ":" + snapshot}
          tips={tips}
          report={d.Context}
          session={item.Key}
          snapshot={snapshot}
        />
      )}
      {d.Context && (
        <ContextProfile
          key={"context-" + item.Key}
          profile={d.Context}
          openGrowth={openGrowth}
          session={item.Key}
          snapshot={snapshot}
        />
      )}
      {focus &&
        (!tips.length ||
          (focus.Kind === "tool_carry" &&
            !tips.some((t) => t.kind === "carry")) ||
          focus.Kind === "input_growth" ||
          focus.Kind === "cache_drop") && (
          <CostFocus
            key={item.Key + focus.Kind}
            opportunity={focus}
            session={item.Key}
            snapshot={snapshot}
          />
        )}
      {!tips.length && <CostCheckPanel key={item.Key} session={item.Key} />}
      {d.Handoffs && (
        <SessionHandoffs
          report={d.Handoffs}
          session={item.Key}
          snapshot={snapshot}
        />
      )}
      <Figures
        items={[
          ["快照内全部请求", fmt(t.Requests), fmt(d.Attempts) + " 次上游尝试"],
          [
            "已报告 Token",
            t.Known ? fmt(t.Input + t.Output) : "未知",
            t.Known + " / " + t.Requests + " 条有计量",
          ],
          [
            "订阅请求",
            fmt(t.Subscription),
            d.Subscription.Known
              ? fmt(d.Subscription.Input + d.Subscription.Output) +
                " tok · " +
                (d.Billing.SubscriptionCache.Samples
                  ? "缓存读取 " + fmt(d.Billing.SubscriptionCache.Read)
                  : d.Billing.SubscriptionCache.Conflicts
                    ? "缓存冲突"
                    : "缓存未报告")
              : t.Subscription
                ? "用量未报告"
                : "按次数单列",
          ],
          [
            "已计价小计",
            t.Priced ? usd(t.Cost) : "暂无",
            t.Priced + " 条计价 · " + d.Unpriced + " 条非订阅未计价",
          ],
        ]}
      />
      <small>
        {d.Unmetered} 条计量未知 · {d.Failures} 条失败 · {d.Canceled} 条取消 ·{" "}
        {d.Unconfirmed} 条未确认。
        金额按请求记录估算，未计价不代表免费。关闭后刷新会话可查看新增请求。
      </small>
      {d.Attribution && (
        <SessionSpend
          rows={d.Attribution}
          carriage={d.Context ? undefined : d.Carriage}
          focusedCarry={d.Opportunity?.Kind === "tool_carry"}
          session={item.Key}
          snapshot={snapshot}
        />
      )}
      <SessionFindings
        session={item.Key}
        snapshot={snapshot}
        findings={otherFindings(d.Findings, !!d.Attribution, d.Opportunity)}
        cacheFocus={d.Opportunity?.Kind === "cache_drop"}
        pairs={d.ComparablePairs}
      />
      <SessionBilling billing={d.Billing} totals={t} />
      <SessionGroups
        session={item.Key}
        snapshot={snapshot}
        groups={d.Groups}
        totals={t}
      />
      <details>
        <summary>输入、输出与上下文</summary>
        <div>
          已报告输入 {t.Known ? fmt(t.Input) : "未知"} · 输出{" "}
          {t.Known ? fmt(t.Output) : "未知"}
        </div>
        <div>
          {d.FirstSamples
            ? "首段均值 " +
              Math.round(d.MeanFirst) +
              " ms · " +
              d.FirstSamples +
              " 条"
            : "首段未知"}
        </div>
        {t.Known >= 2 && (
          <div>
            首末可见输入 · {fmt(d.InputStart)} → {fmt(d.InputEnd)} tok
          </div>
        )}
        {d.PeakID && (
          <div>
            最高已报告用量 ·{" "}
            <SessionSample session={item.Key} snapshot={snapshot} id={d.PeakID}>
              {fmt(d.PeakTokens)} tok ↗
            </SessionSample>
          </div>
        )}
      </details>
      <div className="row">
        <span className="grow">{item.Project || "项目未关联"}</span>
        {count > 0 && label === undefined && (
          <button disabled={busy} onClick={choose}>
            <FolderOpen />
            选择项目
          </button>
        )}
        {!!d.Linked && label === undefined && (
          <button disabled={busy} onClick={() => preview("")}>
            解除会话关联
          </button>
        )}
      </div>
      {!!d.Protected && <small>{d.Protected} 条受任务或专属启动器保护。</small>}
      {label !== undefined && (
        <div className="bindingPreview">
          <b>
            {label ? "关联到 " + label : "解除 " + d.Linked + " 条手动关联"}
          </b>
          <small>
            {label
              ? "将更新本会话中 " +
                count +
                " 条历史请求，包含 " +
                d.Linked +
                " 条已有会话关联。"
              : "原始请求保留。"}{" "}
            仅影响当前记录，不含未来请求。
          </small>
          <div className="row">
            <button disabled={busy} onClick={() => preview(undefined)}>
              取消
            </button>
            <button className="primary" disabled={busy} onClick={save}>
              {label ? "确认关联" : "确认解除"}
            </button>
          </div>
        </div>
      )}
      {message && <small role="alert">{message}</small>}
    </section>
  );
}
