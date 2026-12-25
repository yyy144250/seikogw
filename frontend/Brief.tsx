import { createContext, useContext, useState, lazy, Suspense } from "react";
import { Sparkles } from "lucide-react";
import { Panel } from "./Panel";
import "./styles/brief.css";

const BriefBody = lazy(() => import("./BriefBody"));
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
export function Brief({ source }: { source: BriefSource }) {
  const [selected, pick] = useState<BriefSource>();
  if (useContext(InsideBrief)) return null;
  return (
    <>
      <button
        type="button"
        className="briefTrigger"
        onClick={(e) => {
          e.currentTarget.focus({ preventScroll: true });
          pick(source);
        }}
      >
        <Sparkles size={15} />
        AI 分析
      </button>
      {selected && (
        <BriefPanel source={selected} close={() => pick(undefined)} />
      )}
    </>
  );
}

export function BriefPanel({
  source,
  close,
}: {
  source: BriefSource;
  close: () => void;
}) {
  return (
    <InsideBrief.Provider value={true}>
      <Panel title={titles[source.Kind] + " · AI 分析"} close={close}>
        <Suspense fallback={<small role="status">正在准备本机摘要…</small>}>
          <BriefBody source={source} />
        </Suspense>
      </Panel>
    </InsideBrief.Provider>
  );
}
