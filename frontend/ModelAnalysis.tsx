import { useEffect, useRef, useState } from "react";
import { api, type Price } from "./desktop";
import type { BriefSource, BriefOptions, BriefPreview } from "./Brief";
import { modelReply } from "./modelReply";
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
};

export type AnalysisPlan = {
  ID: string;
  Target: AnalysisTarget;
  Preview: BriefPreview;
  Instruction: string;
  Expires: number;
};

export type AnalysisResult = {
  Answer: string;
  Notice: string;
  Input: number | null;
  Output: number | null;
};

type Props = {
  source: BriefSource;
  options: BriefOptions;
  preview: BriefPreview;
  openEvidence: (key: string) => void;
};

export function ModelAnalysis(props: Props) {
  const [open, toggle] = useState(false);
  return (
    <div className="modelAnalysis">
      <button type="button" aria-expanded={open} onClick={() => toggle(!open)}>
        用我的模型分析
      </button>
      {open && (
        <Targets
          key={JSON.stringify([props.source, props.options, props.preview])}
          {...props}
        />
      )}
    </div>
  );
}

function Targets(props: Props) {
  const [targets, list] = useState<AnalysisTarget[]>();
  const [entry, select] = useState("");
  const [failed, fail] = useState(false);
  useEffect(() => {
    let mounted = true;
    api()
      .AnalysisTargets()
      .then((items) => {
        if (mounted) list(items);
      })
      .catch(() => {
        if (mounted) fail(true);
      });
    return () => {
      mounted = false;
    };
  }, []);
  if (failed)
    return <small role="status">本机目录读取失败，仍可复制给 Agent。</small>;
  if (!targets) return <small role="status">正在读取本机模型目录…</small>;
  if (!targets.length)
    return (
      <small role="status">
        暂无可用的 API 对话模型。可直接复制给
        Agent，或到模型库检查账号和模型可见性。
      </small>
    );
  const target = targets.find((t) => t.Entry === entry);
  return (
    <>
      <small>
        上方是本机计算的事实。请另选负责分析的 API 账号，仅显示本机目录中的可见
        Chat 模型，尚未验证上游兼容性。
      </small>
      <select
        aria-label="负责分析的 API 账号和模型"
        value={entry}
        onChange={(e) => select(e.currentTarget.value)}
      >
        <option value="">请选择分析来源（可能收费）</option>
        {targets.map((t) => (
          <option value={t.Entry} key={t.Entry}>
            {t.Provider} · {t.Account} · {t.Model}
          </option>
        ))}
      </select>
      {target && <SingleAnalysis key={entry} target={target} {...props} />}
    </>
  );
}

function Destination({ target: t }: { target: AnalysisTarget }) {
  return (
    <div className="analysisDestination">
      <div>
        供应商 <bdi>{t.Provider}</bdi> · 账号 <bdi>{t.Account}</bdi>
      </div>
      <div>
        模型 <bdi>{t.Model}</bdi> · 直连 <bdi>{t.Host}</bdi>
      </div>
      <small>
        {t.Price
          ? t.Quote +
            "（美元 / 百万 Token）· 输入 " +
            t.Price.Input +
            " · 缓存读取 " +
            t.Price.Cache +
            " · 输出 " +
            t.Price.Output
          : "价格未知，可能收费"}
      </small>
      <small>
        确认后直发 1 次，可能收费。请求输出上限 {t.MaxOutput}{" "}
        Token，费用无硬上限。独立于网关用量和任务预算。
      </small>
    </div>
  );
}

function SingleAnalysis({
  target,
  source,
  options,
  preview,
  openEvidence,
}: Props & { target: AnalysisTarget }) {
  const [plan, show] = useState<AnalysisPlan>();
  const [result, display] = useState<AnalysisResult>();
  const [notice, say] = useState("");
  const [busy, setBusy] = useState(false);
  const pending = useRef("");
  const mounted = useRef(true);
  const locked = useRef(false);

  function revoke() {
    const id = pending.current;
    pending.current = "";
    if (id)
      void api()
        .CancelAnalysis(id)
        .catch(() => {
          if (mounted.current) say("未能确认撤销，已发出的请求仍可能计费。");
        });
  }
  useEffect(() => {
    mounted.current = true;
    return () => {
      mounted.current = false;
      revoke();
    };
  }, []);
  useEffect(() => {
    if (!plan || busy) return;
    const timer = window.setTimeout(
      () => {
        if (locked.current) return;
        revoke();
        show(undefined);
        say("确认已过期，请重新预览。");
      },
      Math.max(0, plan.Expires - Date.now()),
    );
    return () => window.clearTimeout(timer);
  }, [plan, busy]);

  async function prepare() {
    if (locked.current) return;
    locked.current = true;
    setBusy(true);
    display(undefined);
    say("正在本机核对摘要与账号…");
    try {
      const next = await api().PrepareAnalysis(source, options, target.Entry);
      pending.current = next.ID;
      if (!mounted.current) {
        revoke();
        return;
      }
      if (
        JSON.stringify(next.Preview) !== JSON.stringify(preview) ||
        JSON.stringify(next.Target) !== JSON.stringify(target)
      ) {
        revoke();
        say("摘要或账号信息已变，请重新打开分析面板。");
        return;
      }
      show(next);
      say("");
    } catch {
      say("暂时无法预览，请核对本机记录、模型和账号，或稍后重试。");
    } finally {
      locked.current = false;
      if (mounted.current) setBusy(false);
    }
  }

  async function confirm() {
    if (locked.current || !plan || pending.current !== plan.ID) return;
    locked.current = true;
    setBusy(true);
    say("正在分析，取消后上游仍可能计费。");
    try {
      const answer = await api().ConfirmAnalysis(plan.ID);
      if (mounted.current) {
        display(answer);
        say(answer.Notice);
      }
    } catch {
      if (mounted.current)
        say("确认已失效或配置、摘要有变动。请核对来源后重新预览。");
    } finally {
      locked.current = false;
      pending.current = "";
      if (mounted.current) {
        show(undefined);
        setBusy(false);
      }
    }
  }

  return (
    <>
      <Destination target={target} />
      {plan ? (
        <>
          <b>发送前核对全部文字 · 2 分钟内有效</b>
          <small>系统指令</small>
          <div className="analysisText">{plan.Instruction}</div>
          <small>用户提问</small>
          <div className="analysisText" tabIndex={0}>
            {plan.Preview.Text}
          </div>
          <small>
            将把以上文字发往 <bdi>{target.Host}</bdi>，使用账号{" "}
            <bdi>{target.Account}</bdi>
            。请确认接受该供应商的数据处理方式和收费。取消后仍可能计费。
          </small>
          <div className="row">
            <button
              type="button"
              className="primary"
              disabled={busy}
              onClick={confirm}
            >
              确认发送 1 次
            </button>
            <button
              type="button"
              onClick={() => {
                revoke();
                if (!busy) {
                  show(undefined);
                  say("已撤销，未发送。");
                } else say("正在取消，上游仍可能计费。");
              }}
            >
              {busy ? "取消分析" : "取消发送"}
            </button>
          </div>
        </>
      ) : (
        <button type="button" disabled={busy} onClick={prepare}>
          预览发送内容
        </button>
      )}
      {notice && <small role="status">{notice}</small>}
      {result && (
        <>
          <small>
            本次独立分析 · 上游报告输入 {result.Input ?? "未知"} · 输出{" "}
            {result.Output ?? "未知"} Token
          </small>
          {result.Answer && (
            <Explanation
              answer={result.Answer}
              preview={preview}
              openEvidence={openEvidence}
            />
          )}
        </>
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
      <b>模型解释 · 未核实</b>
      <small>
        上方摘要来自本机计算。可点击编号仅表示能查到对应请求，不能证明模型的说法。请核对后再采取行动。
      </small>
      {reply.warning && <small role="status">{reply.warning}</small>}
      <dl className="analysisText" tabIndex={0}>
        {reply.sections.map((section) => (
          <div key={section.title}>
            <dt>{section.title}</dt>
            <dd>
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
            </dd>
          </div>
        ))}
      </dl>
    </div>
  );
}
