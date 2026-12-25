import { useEffect, useState } from "react";
import { api, type Price } from "./desktop";
import type { BriefSource, BriefOptions, BriefPreview } from "./Brief";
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
        上方为待分析的本机记录。请另选负责分析的 API
        账号，仅显示本机目录中的可见 Chat 模型，尚未验证上游兼容性。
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
      {target && <Destination target={target} />}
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
