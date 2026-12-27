import { useEffect, useRef, useState } from "react";
import { Sparkles } from "lucide-react";
import { api, type Price } from "./desktop";
import type { BriefSource, BriefOptions, BriefPreview } from "./Brief";
import { useReport } from "./Explore";
import type { AnalysisGuard } from "./analysisGuard";
import { modelReply } from "./modelReply";
import {
  analysisChoice,
  enqueuePreview,
  matchesPlan,
  resolveChoice,
  type Choice,
} from "./analysisPlan";
import "./styles/modelAnalysis.css";

export type AnalysisTarget = {
  Entry: string;
  Provider: string;
  Account: string;
  Host: string;
  Model: string;
  Price: Price | null;
  Quote: string;
  MaxOutput: number;
  OutputLimits: number[];
};

export type AnalysisPlan = {
  ID: string;
  Target: AnalysisTarget;
  OutputLimit: number;
  Preview: BriefPreview;
  Instruction: string;
  Expires: number;
};

export type AnalysisResult = {
  Answer: string;
  Notice: string;
  Input: number | null;
  Output: number | null;
  Truncated: boolean;
};

let lastConfirmed: Choice | undefined;
export function useAnalysisSettings(guard: AnalysisGuard) {
  const [choice, select] = useState(lastConfirmed);
  const [busy, setBusy] = useState(false);
  const [revision, update] = useState(0);
  return {
    choice,
    guard,
    select,
    busy,
    setBusy,
    revision,
    refresh: () => update((n) => n + 1),
  };
}

type Props = {
  source: BriefSource;
  options: BriefOptions;
  preview: BriefPreview;
  openEvidence: (key: string) => void;
  settings: ReturnType<typeof useAnalysisSettings>;
};

const tokens = (n: number) => n.toLocaleString("zh-CN");

export function ModelAnalysis(props: Props) {
  const { data: targets, notice } = useReport(
    props.settings.revision,
    async () => (await api().AnalysisTargets()) ?? [],
  );
  const { choice, select, busy } = props.settings;
  if (!targets) return notice;
  if (!targets.length)
    return (
      <small role="status">
        暂无可用的 API 对话模型。这里不列出订阅和路由组。你仍可复制给
        Agent，或到模型库检查 API 账号和模型可见性。
      </small>
    );
  const selected = resolveChoice(targets, choice);
  const target = selected?.target;
  const limit = selected?.limit;
  return (
    <div className="modelAnalysis">
      <label>
        分析模型
        <select
          aria-label="分析模型"
          disabled={busy}
          value={target?.Entry ?? ""}
          onChange={(e) => {
            const t = targets.find((t) => t.Entry === e.currentTarget.value);
            if (t) select(analysisChoice(t, t.MaxOutput));
          }}
        >
          <option value="" disabled>
            选择 API 账号和模型
          </option>
          {targets.map((t) => (
            <option value={t.Entry} key={t.Entry}>
              {t.Model} · {t.Provider} · {t.Account}
            </option>
          ))}
        </select>
      </label>
      <label>
        输出上限
        <select
          aria-label="输出上限"
          disabled={busy || !target || target.OutputLimits.length < 2}
          value={limit ?? ""}
          onChange={(e) =>
            target &&
            select(analysisChoice(target, Number(e.currentTarget.value)))
          }
        >
          {!target && <option value="">随模型选择</option>}
          {target?.OutputLimits.map((n) => (
            <option key={n} value={n}>
              {tokens(n)} Token
            </option>
          ))}
        </select>
      </label>
      {selected ? (
        <SingleAnalysis
          key={JSON.stringify([
            selected.target.Entry,
            selected.limit,
            props.options.Question,
          ])}
          {...props}
          {...selected}
        />
      ) : (
        <>
          <button type="button" disabled className="primary">
            <Sparkles />
            确认分析
          </button>
          <small className="analysisWide">
            {choice
              ? "上次的分析来源已变化，请重新选择。"
              : "请选择负责分析的模型。"}
            只在确认时直发一次，可能收费。
          </small>
        </>
      )}
    </div>
  );
}

function SingleAnalysis({
  target,
  limit,
  source,
  options,
  preview,
  openEvidence,
  settings,
}: Props & {
  target: AnalysisTarget;
  limit: number;
}) {
  const [plan, show] = useState<AnalysisPlan>();
  const [result, display] = useState<AnalysisResult>();
  const [problem, warn] = useState("");
  const [cancellation, cancel] = useState<"pending" | "failed">();
  const [blocked, remind] = useState(false);
  const progress = useRef<HTMLDivElement>(null);
  const active = useRef("");
  const mounted = useRef(true);
  const { busy, setBusy, select, refresh, guard } = settings;

  // 确认或取消按钮禁用后，保留对话框内的键盘焦点。Tab 可移到取消按钮。
  useEffect(() => {
    if (busy) progress.current?.focus({ preventScroll: true });
  }, [busy, cancellation]);

  // 换模型、调整上限或修改分享范围都挂载新表单。拿到结果后仅在
  // 本机准备下次确认，短暂禁用按钮以防连点。唯一的发送入口是 confirm。
  useEffect(() => {
    mounted.current = true;
    let disposed = false,
      id = "";
    let timer: number | undefined;
    function revoke() {
      if (!id) return;
      // 清理已消费的预览时，确认可能已经返回，或用户刚刚点过取消。
      if (id === active.current)
        void guard.cancel(
          id,
          (ticket) => api().CancelAnalysis(ticket),
          () => {},
        );
      else
        void api()
          .CancelAnalysis(id)
          .catch(() => {});
      id = "";
    }
    const prepare = () =>
      enqueuePreview(async () => {
        if (disposed) return;
        try {
          const next = await api().PrepareAnalysisWithLimit(
            source,
            options,
            target.Entry,
            limit,
          );
          id = next.ID;
          if (disposed) {
            revoke();
            return;
          }
          if (!matchesPlan(next, target, limit, preview)) {
            revoke();
            warn("模型、上限或摘要已变化，请重新核对。");
            return;
          }
          active.current = "";
          show(next);
          timer = window.setTimeout(
            () => {
              if (disposed || active.current) return;
              revoke();
              show(undefined);
              warn("预览已过期，再次分析前请重新核对。");
            },
            Math.max(0, next.Expires - Date.now()),
          );
        } catch {
          if (!disposed) warn("无法核对本机摘要和账号，请检查模型是否可用。");
        }
      });
    const start = window.setTimeout(
      prepare,
      result ? 850 : options.Question ? 240 : 0,
    );
    return () => {
      mounted.current = false;
      window.clearTimeout(start);
      disposed = true;
      window.clearTimeout(timer);
      revoke();
    };
  }, [result]);

  async function confirm() {
    if (active.current || !plan || !matchesPlan(plan, target, limit, preview))
      return;
    if (
      !guard.start(plan.ID, () => {
        remind(true);
        progress.current?.focus();
        progress.current?.scrollIntoView({ block: "nearest" });
      })
    )
      return;
    active.current = plan.ID;
    cancel(undefined);
    remind(false);
    setBusy(true);
    try {
      const answer = await api().ConfirmAnalysis(plan.ID);
      lastConfirmed = analysisChoice(target, limit);
      if (mounted.current) {
        show(undefined);
        display(answer);
      }
    } catch {
      if (mounted.current) warn("确认已失效或配置、摘要发生变化，请重新核对。");
    } finally {
      guard.finish(plan.ID);
      if (mounted.current) setBusy(false);
    }
  }

  const next = target.OutputLimits.find((n) => n > limit);
  return (
    <>
      {problem && !busy ? (
        <button type="button" onClick={refresh}>
          重新核对
        </button>
      ) : (
        <button
          type="button"
          className={result ? "" : "primary"}
          disabled={busy || !plan}
          onClick={confirm}
        >
          {!result && <Sparkles />}
          {busy
            ? "分析中…"
            : result
              ? "再次分析"
              : plan
                ? "确认分析"
                : "核对中…"}
        </button>
      )}
      <div className="analysisWide analysisDestination">
        <small>
          直连 <bdi>{target.Host}</bdi> ·{" "}
          <bdi>
            {target.Provider} / {target.Account} / {target.Model}
          </bdi>
        </small>
        <small>
          {target.Price
            ? target.Quote +
              "（美元 / 百万 Token）· 输入 " +
              target.Price.Input +
              " · 缓存读取 " +
              target.Price.Cache +
              " · 输出 " +
              target.Price.Output
            : "价格未知"}
          。每次确认直发一次，可能收费，不受网关和任务预算限制。
        </small>
      </div>
      {busy && (
        <div className="analysisWide row" ref={progress} tabIndex={-1}>
          <small role="status" className="grow">
            {cancellation === "pending"
              ? "正在请求取消，请等待分析结果。"
              : cancellation === "failed"
                ? "未能确认取消，可重试或等待分析结果。"
                : blocked
                  ? "分析中，暂不能关闭。请等待结果或选择取消分析。"
                  : "正在等待分析结果。"}
            取消后上游仍可能计费。
          </small>
          <button
            type="button"
            disabled={cancellation === "pending"}
            onClick={() => {
              void guard.cancel(
                active.current,
                (id) => {
                  cancel("pending");
                  return api().CancelAnalysis(id);
                },
                () => {
                  if (mounted.current) cancel("failed");
                },
              );
            }}
          >
            {cancellation === "pending"
              ? "正在取消…"
              : cancellation === "failed"
                ? "重试取消"
                : "取消分析"}
          </button>
        </div>
      )}
      {problem && (
        <small className="analysisWide" role="status">
          {problem}
        </small>
      )}
      {result && !busy && (
        <div className="analysisWide analysisResult">
          {result.Notice && (
            <div className="analysisWarning" role="status">
              <span>
                {result.Notice}
                {result.Truncated &&
                  !next &&
                  "已是最高档，可缩小范围或更换分析模型。"}
              </span>
              {result.Truncated && next && (
                <button
                  type="button"
                  onClick={() => select(analysisChoice(target, next))}
                >
                  调至 {tokens(next)} Token
                </button>
              )}
            </div>
          )}
          {result.Answer && (
            <Explanation
              answer={result.Answer}
              preview={preview}
              openEvidence={openEvidence}
            />
          )}
          <small>
            本次分析用量 · 输入{" "}
            {result.Input == null ? "未知" : tokens(result.Input)} · 输出{" "}
            {result.Output == null ? "未知" : tokens(result.Output)} Token
          </small>
        </div>
      )}
      {plan && (
        <details className="analysisWide analysisInstruction">
          <summary>系统指令与发送范围</summary>
          <p>{plan.Instruction}</p>
          <small>
            仅发送以上指令、问题和脱敏摘要。输出上限 {tokens(plan.OutputLimit)}{" "}
            Token，部分模型的推理也占用输出额度。
          </small>
        </details>
      )}
    </>
  );
}

function Explanation({
  answer,
  preview,
  openEvidence,
}: Pick<Props, "preview" | "openEvidence"> & { answer: string }) {
  const reply = modelReply(answer, preview);
  return (
    <div className="analysisExplanation" role="region" aria-label="模型解释">
      <div className="row">
        <b>AI 解读</b>
        <small>仅供参考，可按编号核对原记录</small>
      </div>
      {reply.warning && <small role="status">{reply.warning}</small>}
      <div className="analysisText" tabIndex={0}>
        {reply.sections.map((section) => (
          <div key={section.title}>
            {section.title && <b>{section.title}</b>}
            <p>
              {section.parts.map(({ text, link }, i) =>
                link ? (
                  <button
                    type="button"
                    aria-label={"回查原请求 " + link}
                    key={i}
                    onClick={() => openEvidence(link)}
                  >
                    {text} ↗
                  </button>
                ) : (
                  text
                ),
              )}
            </p>
          </div>
        ))}
      </div>
    </div>
  );
}
