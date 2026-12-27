import { ModelAnalysis, useAnalysisSettings } from "./ModelAnalysis";
import type { AnalysisGuard } from "./analysisGuard";
import type { BriefSource, BriefOptions, BriefPreview } from "./Brief";
import { MAX_QUESTION, questionError, withQuestion } from "./briefQuestion";
import { useState } from "react";
import { Copy } from "lucide-react";
import { useReport } from "./Explore";
import { api } from "./desktop";
import { RequestDetail } from "./RequestDetail";
import type { Call } from "./history";
const initial: BriefOptions = { Samples: false, Amounts: false, Exclude: [] };

export default function BriefBody({
  guard,
  source,
  sessionNames,
}: {
  source: BriefSource;
  guard: AnalysisGuard;
  sessionNames?: string[];
}) {
  const [draft, change] = useState("");
  const question = draft.trim();
  const error = questionError(draft);
  const settings = useAnalysisSettings(guard);
  const [options, set] = useState(initial);
  const { data, notice } = useReport([source, options, settings.revision], () =>
    api().AnalysisPreview(source, options),
  );
  const preview = data && !error ? withQuestion(data, question) : undefined;
  const group = source.Kind !== "request";
  const amounts = source.Kind !== "quality" || options.Samples;
  function toggle(id: string) {
    set((o) => ({
      ...o,
      Exclude: o.Exclude.includes(id)
        ? o.Exclude.filter((v) => v !== id)
        : [...o.Exclude, id],
    }));
  }
  return (
    <div className="briefBody">
      <div className="row briefTools">
        {group ? (
          <div className="sources grow" aria-label="分享范围">
            <button
              disabled={settings.busy}
              aria-pressed={!options.Samples}
              onClick={() =>
                options.Samples &&
                set((o) => ({
                  ...o,
                  Samples: false,
                  Amounts: source.Kind !== "quality" && o.Amounts,
                }))
              }
            >
              仅统计
            </button>
            <button
              disabled={settings.busy}
              aria-pressed={options.Samples}
              onClick={() =>
                !options.Samples && set((o) => ({ ...o, Samples: true }))
              }
            >
              附关键样本
            </button>
          </div>
        ) : (
          <b className="grow">请求结果与计量</b>
        )}
        {amounts && (
          <label className="briefChoice">
            <input
              type="checkbox"
              disabled={settings.busy}
              checked={options.Amounts}
              onChange={(e) => set({ ...options, Amounts: e.target.checked })}
            />
            包含已计价金额
          </label>
        )}
        {preview && <CopyBrief content={preview.Text} key={preview.Text} />}
      </div>
      {sessionNames?.length && (
        <div className="briefNames">
          {sessionNames.map((name, i) => (
            <span key={i} title={name}>
              <b>会话 {i + 1}</b> <bdi>{name}</bdi>
            </span>
          ))}
          <small>标题仅本机可见</small>
        </div>
      )}
      {data?.Summary && (
        <div className="briefSummary">
          <b>本机速读</b>
          <span>{data.Summary}</span>
        </div>
      )}
      {!group && (
        <div className="relatedEvidence">
          <label className="briefChoice">
            <input
              type="checkbox"
              disabled={settings.busy}
              checked={!!options.Related}
              onChange={(e) => set({ ...options, Related: e.target.checked })}
            />
            关联分析
          </label>
          <small>
            附上前后 10 分钟的线路统计、相邻请求结果、原会话进展和原线路核对。不含对话正文。
          </small>
          {data?.Context && (
            <ul>
              {data.Context.map((line) => (
                <li key={line}>{line}</li>
              ))}
            </ul>
          )}
        </div>
      )}
      <div className="briefQuestion">
        <label htmlFor="brief-question">
          想问什么？<small>选填 · 留空使用默认问题</small>
        </label>
        <textarea
          id="brief-question"
          aria-label="想问什么"
          aria-describedby="question-help"
          aria-invalid={!!error}
          placeholder={data?.Text.split("\n", 1)[0] || "输入你的问题"}
          disabled={settings.busy}
          rows={2}
          value={draft}
          onChange={(e) => change(e.currentTarget.value)}
        />
        <div className="row">
          <small id="question-help" className="grow">
            问题将随摘要发送或复制，请勿填写密钥、账号等隐私信息。
          </small>
          <small>
            {Array.from(draft).length} / {MAX_QUESTION}
          </small>
        </div>
        {error && <small role="alert">{error}</small>}
      </div>
      {data ? (
        <>
          {options.Samples && (
            <div className="row briefSamples">
              {data.Choices?.length ? (
                data.Choices.map(({ ID, Key, Session }, index) => (
                  <label className="briefChoice" key={ID}>
                    <input
                      type="checkbox"
                      disabled={settings.busy}
                      checked={!options.Exclude.includes(ID)}
                      onChange={() => toggle(ID)}
                    />
                    {Session
                      ? "会话 " + Session + " 样本"
                      : "样本 " + (index + 1)}
                    {Key ? " · " + Key : "（未分享）"}
                  </label>
                ))
              ) : (
                <small>本次没有可附的样本，仍可复制统计。</small>
              )}
            </div>
          )}
          {preview && (
            <Share
              settings={settings}
              key={JSON.stringify([source, options, settings.revision])}
              source={
                data.Snapshot ? { ...source, Snapshot: data.Snapshot } : source
              }
              options={{ ...options, Question: question }}
              preview={preview}
            />
          )}
        </>
      ) : (
        <div>
          {notice}
          <small>如无法读取，请返回原页面刷新后重新选择。</small>
        </div>
      )}
    </div>
  );
}

function Share({
  settings,
  source,
  options,
  preview,
}: {
  settings: ReturnType<typeof useAnalysisSettings>;
  source: BriefSource;
  options: BriefOptions;
  preview: BriefPreview;
}) {
  const [row, inspect] = useState<Call>();
  const [failed, fail] = useState(false);
  async function openEvidence(key: string) {
    const id = preview.Links[key];
    if (!id) return;
    try {
      const r = (await api().Activity({ ID: id, Snapshot: source.Snapshot }))
        .Rows[0];
      if (r?.ID !== id) throw Error();
      fail(false);
      inspect(r);
    } catch {
      fail(true);
    }
  }
  return (
    <section className="briefBody">
      <ModelAnalysis
        settings={settings}
        source={source}
        options={options}
        preview={preview}
        openEvidence={openEvidence}
      />
      <details className="briefPayload">
        <summary>查看发送内容 · {preview.Keys.length} 条依据</summary>
        <small>
          原记录已隐去账号、地址、原名、请求编号和正文，M
          表示临时模型名。你输入的问题会原样附上。
          {preview.Omitted > 0 ? "已省略 " + preview.Omitted + " 项。" : ""}
        </small>
        <pre className="briefText" tabIndex={0}>
          {preview.Text}
        </pre>
      </details>
      {Object.keys(preview.Links).length > 0 && (
        <div className="row">
          <small>回查原请求</small>
          {preview.Keys.filter((k) => preview.Links[k]).map((k) => (
            <button
              key={k}
              className="sampleLink"
              onClick={(e) => {
                e.currentTarget.focus({ preventScroll: true });
                openEvidence(k);
              }}
            >
              {k} ↗
            </button>
          ))}
        </div>
      )}
      {failed && <small role="status">此请求已不可用</small>}

      <details className="briefJson">
        <summary>仅数据 JSON</summary>
        <CopyBrief content={preview.JSON} json />
        <pre className="briefText" tabIndex={0}>
          {preview.JSON}
        </pre>
      </details>
      {row && <RequestDetail row={row} close={() => inspect(undefined)} />}
    </section>
  );
}

function CopyBrief({
  content,
  json = false,
}: {
  content: string;
  json?: boolean;
}) {
  const [status, say] = useState<"copied" | "failed">();
  return (
    <>
      <button
        type="button"
        onClick={async () => {
          try {
            await window.runtime.ClipboardSetText(content);
            say("copied");
          } catch {
            say("failed");
          }
        }}
      >
        <Copy size={15} />
        <span aria-live="polite">
          {status === "copied" ? "已复制" : json ? "复制 JSON" : "复制给 Agent"}
        </span>
      </button>
      {status === "failed" && (
        <small role="status">无法访问剪贴板，请展开下方内容手动复制。</small>
      )}
    </>
  );
}
