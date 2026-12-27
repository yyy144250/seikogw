import { createContext, useContext, useState, lazy, Suspense } from "react";
import { Sparkles } from "lucide-react";
import { createAnalysisGuard } from "./analysisGuard";
import { Panel } from "./Panel";
import "./styles/brief.css";

const BriefBody = lazy(() => import("./BriefBody"));
export type BriefSource = {
  Kind: "daily" | "request" | "session" | "quality";
  ID?: string;
  IDs?: string[];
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
  Question?: string;
  Related?: boolean;
};
export type BriefPreview = {
  Summary?: string;
  Snapshot?: number;
  Context?: string[];
  Text: string;
  JSON: string;
  Links: Record<string, string>;
  Keys: string[];
  Choices: { ID: string; Key: string; Session?: number }[] | null;
  Omitted: number;
};

const InsideBrief = createContext(false);
const titles = {
  daily: "今日消耗日报",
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
  sessionNames,
  close,
}: {
  source: BriefSource;
  sessionNames?: string[];
  close: () => void;
}) {
  const [guard] = useState(createAnalysisGuard);
  return (
    <InsideBrief.Provider value={true}>
      <Panel
        title={
          source.IDs?.length
            ? `对比 ${source.IDs.length} 个会话 · AI 分析`
            : titles[source.Kind] + " · AI 分析"
        }
        close={() => guard.dismiss(close)}
      >
        <Suspense fallback={<small role="status">正在准备本机摘要…</small>}>
          <BriefBody
            guard={guard}
            source={source}
            sessionNames={sessionNames}
          />
        </Suspense>
      </Panel>
    </InsideBrief.Provider>
  );
}
