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
  const options = initial;
  const { data, notice } = useReport([source, options], () =>
    api().AnalysisPreview(source, options),
  );
  if (!data)
    return (
      <div className="briefBody">
        {notice}
        <small>如无法读取，请返回原页面刷新后重新选择。</small>
      </div>
    );
  return (
    <Share
      key={JSON.stringify(options)}
      source={source}
      options={options}
      preview={data}
    />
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
      {row && <RequestDetail row={row} close={() => inspect(undefined)} />}
    </section>
  );
}
