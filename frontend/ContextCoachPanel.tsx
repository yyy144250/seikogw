import { CostCheckPanel } from "./CostCheckPanel";
import { useState } from "react";
import { ArrowUpRight, Check, Copy, Sparkles } from "lucide-react";
import { coachPrompt, copyCoach, type Tip } from "./contextCoach";
import type { ContextReport } from "./contextMetrics";
import { GrowthTimeline } from "./GrowthTimeline";
import { SessionSample } from "./SessionFindings";
import "./styles/contextCoach.css";

type Scope = { session: string; snapshot: number };

export function ContextCoach({
  tips,
  report,
  dailyLink,
  ...scope
}: Scope & {
  tips: Tip[];
  report: ContextReport;
  dailyLink?: React.ReactNode;
}) {
  const [kind, choose] = useState<Tip["kind"]>();
  const [handoff, setHandoff] = useState(false);
  const tip = tips.find((t) => t.kind === kind) ?? tips[0];
  if (!tip) return null;
  const prompt = coachPrompt(tip, handoff);

  return (
    <section
      className={dailyLink ? "contextCoach dailyCoach" : "contextCoach"}
      aria-label="上下文优化助手"
    >
      <div className="row coachHead">
        <h2>
          <Sparkles aria-hidden />
          上下文优化助手
        </h2>
        <small>{dailyLink ? "仅统计今天" : "本机分析"}</small>
        {tips.length > 1 && (
          <div
            className="row segments coachChoices"
            role="group"
            aria-label="选择优化建议"
          >
            {tips.map((t) => (
              <button
                key={t.kind}
                data-kind={t.kind}
                aria-pressed={tip.kind === t.kind}
                onClick={() => {
                  if (tip.kind !== t.kind) {
                    choose(t.kind);
                    setHandoff(false);
                  }
                }}
              >
                {t.tab}
              </button>
            ))}
          </div>
        )}
      </div>
      <div className="coachFinding" aria-live="polite">
        <strong>{tip.title}</strong>
        <p>{tip.evidence}</p>
      </div>
      <CoachLinks key={tip.kind} tip={tip} report={report} {...scope} />
      <div className="row coachAction">
        <p className="grow">
          {handoff ? "先在原对话生成摘要，再把摘要粘贴到新会话。" : tip.action}
        </p>
        <CopyButton key={prompt} prompt={prompt} handoff={handoff} />
      </div>
      <details className="coachPreview">
        <summary>
          {handoff ? "预览交接指令 · 切换用途" : "预览指令或准备换会话"}
        </summary>
        <div className="row segments" role="group" aria-label="选择指令用途">
          <button
            aria-pressed={!handoff}
            data-mode="continue"
            onClick={() => setHandoff(false)}
          >
            继续当前会话
          </button>
          <button
            aria-pressed={handoff}
            data-mode="handoff"
            onClick={() => setHandoff(true)}
          >
            准备换会话
          </button>
        </div>
        <p>{prompt}</p>
        <small>
          只复制以上文字，不会自动发送。
          {handoff ? "新会话会单独统计。" : "复查时请留在当前会话。"}
        </small>
      </details>
      {dailyLink ? (
        <div className="row coachScope">
          <span className="grow">
            整段会话可能跨天，请在完整会话里选一项跟踪。
          </span>
          {dailyLink}
        </div>
      ) : (
        <CostCheckPanel
          session={scope.session}
          target={tip.target}
          handoff={handoff}
        />
      )}
    </section>
  );
}

function CopyButton({ prompt, handoff }: { prompt: string; handoff: boolean }) {
  const [status, set] = useState<"idle" | "busy" | "done" | "failed">("idle");
  return (
    <>
      <button
        className="primary coachCopy"
        disabled={status === "busy"}
        onClick={async () => {
          set("busy");
          set(
            (await copyCoach(prompt, (text) =>
              window.runtime.ClipboardSetText(text),
            ))
              ? "done"
              : "failed",
          );
        }}
      >
        {status === "done" ? <Check /> : <Copy />}
        <span role="status">
          {status === "done"
            ? "已复制 · 去粘贴"
            : status === "busy"
              ? "复制中…"
              : status === "failed"
                ? "重试复制"
                : handoff
                  ? "复制交接指令"
                  : "复制给 Codex"}
        </span>
      </button>
      {status === "failed" && (
        <small role="alert">复制失败，请展开预览手动复制。</small>
      )}
    </>
  );
}

function CoachLinks({
  tip,
  report,
  ...scope
}: Scope & { tip: Tip; report: ContextReport }) {
  const [open, show] = useState(false);
  if (tip.links)
    return (
      <div className="row coachLinks">
        <SessionSample {...scope} id={tip.links[0]}>
          首次携带
        </SessionSample>
        <SessionSample {...scope} id={tip.links[1]}>
          最近携带
        </SessionSample>
      </div>
    );
  if (!tip.index || !report.Growth) return null;
  return (
    <div className="row coachLinks">
      <button className="bare coachJump" onClick={() => show(true)}>
        查看第 {tip.index} 次 <ArrowUpRight aria-hidden />
      </button>
      {open && (
        <GrowthTimeline
          {...scope}
          initialIndex={tip.index}
          summary={report.Growth}
          legacy={report.Legacy}
          close={() => show(false)}
        />
      )}
    </div>
  );
}
