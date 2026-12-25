import {ModelAnalysis} from "./ModelAnalysis";
import { createContext, useContext, useState } from "react";
import { Copy, FileText } from "lucide-react";
import { Panel } from "./Panel";
import { useReport } from "./Explore";
import { api } from "./desktop";
import { RequestDetail } from "./RequestDetail";
import type { Call } from "./history";
import "./styles/brief.css";

export type BriefSource = {
  Kind: "request" | "session" | "quality";
  ID?: string;
  Snapshot?: number;
  From?: number;
  Until?: number;
  Provider?: number;
  SourceKind?: string;
  Model?: string;
  Account?: string;
  SingleAccount?: boolean;
};
export type BriefOptions = {
  Samples: boolean;
  Amounts: boolean;
  Exclude: string[];
};
export type BriefPreview = {
  Text: string;
  JSON: string;
  Links: Record<string, string>;
  Keys: string[];
  Choices: { ID: string; Key: string }[] | null;
  Omitted: number;
};

const InsideBrief = createContext(false);
const titles = {
  request: "单次请求",
  session: "会话消耗",
  quality: "线路变化",
};
const initial: BriefOptions = { Samples: false, Amounts: false, Exclude: [] };

export function Brief({ source }: { source: BriefSource }) {
  const [selected, pick] = useState<BriefSource>();
  if (useContext(InsideBrief)) return null;
  return (
    <>
      <button
        type="button"
        className="briefTrigger"
        onClick={() => pick(source)}
      >
        <FileText size={15} />
        分析
      </button>
      {selected && (
        <InsideBrief.Provider value={true}>
          <Panel
            title={titles[selected.Kind] + "分析"}
            close={() => pick(undefined)}
          >
            <BriefBody source={selected} />
          </Panel>
        </InsideBrief.Provider>
      )}
    </>
  );
}

function BriefBody({ source }: { source: BriefSource }) {
  const [options, set] = useState(initial);
  const { data, notice } = useReport([source, options], () =>
    api().AnalysisPreview(source, options),
  );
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
      <div className="row">
        {group ? (
          <div className="sources grow" aria-label="分享范围">
            <button
              aria-pressed={!options.Samples}
              onClick={() =>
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
              aria-pressed={options.Samples}
              onClick={() => set((o) => ({ ...o, Samples: true }))}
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
              checked={options.Amounts}
              onChange={(e) => set({ ...options, Amounts: e.target.checked })}
            />
            包含已计价金额
          </label>
        )}
      </div>
      {data ? (
        <>
          <div>
            <small>
              本机脱敏 · 已隐去账号、地址、原名、请求编号和正文。M
              表示临时模型名。
              {data.Omitted > 0 ? "已省略 " + data.Omitted + " 项。" : ""}
            </small>
            {options.Samples && (
              <div className="row briefSamples">
                {data.Choices?.length ? (
                  data.Choices.map(({ ID, Key }, index) => (
                    <label className="briefChoice" key={ID}>
                      <input
                        type="checkbox"
                        checked={!options.Exclude.includes(ID)}
                        onChange={() => toggle(ID)}
                      />
                      样本 {index + 1}
                      {Key ? " · " + Key : "（未分享）"}
                    </label>
                  ))
                ) : (
                  <small>本次没有可附的样本，仍可复制统计。</small>
                )}
              </div>
            )}
          </div>
          <Share
            key={JSON.stringify(options)}
            source={source}
            options={options}
            preview={data}
          />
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
  source,
  options,
  preview,
}: {
  source: BriefSource;
  options: BriefOptions;
  preview: BriefPreview;
}) {
  const [json, toggle] = useState(false);
  const [status, say] = useState("");
  const content = json ? preview.JSON : preview.Text;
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
      <div className="row">
        <div className="sources grow" aria-label="复制格式">
          {["带提问", "仅数据 JSON"].map((label, i) => (
            <button
              key={label}
              aria-pressed={json === !!i}
              onClick={() => {
                toggle(!!i);
                say("");
              }}
            >
              {label}
            </button>
          ))}
        </div>
        <button
          className="primary"
          onClick={async () => {
            try {
              await window.runtime.ClipboardSetText(content);
              say(json ? "已复制 JSON" : "已复制，可粘贴到现有对话");
            } catch {
              say("无法访问剪贴板，请手动选取下方文字。");
            }
          }}
        >
          <Copy size={15} />
          {json ? "复制 JSON" : "复制给 Agent"}
        </button>
      </div>
      {status && <small role="status">{status}</small>}
      <small>以下是完整复制内容。粘贴到外部工具后，数据由该工具处理。</small>
      <pre className="briefText" tabIndex={0} key={content}>
        {content}
      </pre>
      {Object.keys(preview.Links).length > 0 && (
        <div className="row">
          <small>回查原请求</small>
          {preview.Keys.filter((k) => preview.Links[k]).map((k) => (
            <button
              key={k}
              className="sampleLink"
              onClick={() => openEvidence(k)}
            >
              {k} ↗
            </button>
          ))}
        </div>
      )}
      {failed && <small role="status">此请求已不可用</small>}
      <ModelAnalysis source={source} options={options} preview={preview} openEvidence={openEvidence} />
      {row && <RequestDetail row={row} close={() => inspect(undefined)} />}
    </section>
  );
}
