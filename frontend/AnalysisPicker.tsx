import { AgentEntry } from "./AgentEntry";
import { useState } from "react";
import { ArrowUpRight, ChevronRight, RefreshCw } from "lucide-react";
import { api } from "./desktop";
import { Page, pages } from "./navigation";
import { Panel } from "./Panel";
import { useReport } from "./Explore";
import { BriefPanel, type BriefSource } from "./Brief";
import { clientName, fmt, outcome } from "./activity";
import { sessionTitle } from "./sessionCenter";
import { useSessionSelection } from "./SessionPicker";
import { MAX_SESSIONS } from "./sessionSelection";
import { analysisSources } from "./analysisSources";
import "./styles/analysisPicker.css";

const tabs = {
  request: {
    title: "最近请求",
    purpose: "过去 24 小时的最近 12 条网关请求",
    page: Page.usage,
    empty: "暂无网关请求。客户端通过网关调用后，可在这里查看。",
  },
  session: {
    title: "会话消耗",
    purpose: "最近 12 个会话的用量和消耗构成",
    page: Page.sessions,
    empty: "暂无可识别的会话。也可以从最近请求中单独选择一条。",
  },
  quality: {
    title: "线路变化",
    purpose: "同一供应商和模型，比较近 7 天与前 7 天",
    page: Page.health,
    empty: "近 14 天没有可分析的线路记录。仅做过主动检测的线路不会列出。",
  },
};
type Choice = Awaited<ReturnType<typeof analysisSources>>[number];
type Props = {
  names: Map<number, string>;
  nav: (page: number) => void;
  close: () => void;
};
const stamp = new Intl.DateTimeFormat("zh-CN", {
  month: "numeric",
  day: "numeric",
  hour: "2-digit",
  minute: "2-digit",
  second: "2-digit",
  hour12: false,
});

function describe(item: Choice, names: Props["names"]) {
  if ("request" in item) {
    const r = item.request;
    const state =
      r.Outcome === "success" && !r.StreamEnd
        ? "旧记录 · 结束未知"
        : outcome(r);
    return {
      title: r.Upstream || r.Model || "未知模型",
      note: clientName(r.Client) + " · " + stamp.format(r.At),
      metric: state + (r.Status ? " · " + r.Status : ""),
      failed: r.Outcome === "failure" || state === "失败",
    };
  }
  if ("session" in item) {
    const r = item.session;
    return {
      title: sessionTitle(r),
      note:
        clientName(r.Client) +
        " · " +
        stamp.format(r.Latest) +
        " · " +
        fmt(r.Count) +
        " 次请求",
      metric: r.Known ? "已报 " + fmt(r.Tokens) + " Token" : "用量未知",
    };
  }
  const r = item.line;
  return {
    title: r.Model || "未知模型",
    note: names.get(r.Provider) || "供应商 #" + r.Provider,
    metric:
      "请求 " +
      fmt(r.Previous.Requests) +
      " → " +
      fmt(r.Current.Requests) +
      " 次",
  };
}

export default function AnalysisPicker({ names, close, nav }: Props) {
  const [kind, choose] = useState<keyof typeof tabs>("request");
  const [rev, refresh] = useState(0);
  const [selected, select] = useState<BriefSource>();
  const { data, notice } = useReport([kind, rev], () =>
    analysisSources(api(), kind),
  );
  const sessions = useSessionSelection(
    kind === "session" ? data?.[0]?.source.Snapshot : undefined,
  );
  const tab = tabs[kind];
  return (
    <Panel
      title="AI 分析"
      close={close}
      scrollKey={kind}
      toolbar={
        <div className="panelTools analysisPickerTools">
          {kind === "session" ? (
            <div className="analysisSessionControls">
              {sessions.controls ?? (
                <p>
                  点开单个会话，或勾选多个会话一起分析，最多 {MAX_SESSIONS} 个。
                </p>
              )}
            </div>
          ) : (
            <p>一次分享可预览后复制，也可用自己的 API 模型分析。持续查询请连接 Agent。</p>
          )}
          <div className="row">
            <div className="sources grow" role="group" aria-label="数据来源">
              {(Object.keys(tabs) as Array<keyof typeof tabs>).map((key) => (
                <button
                  key={key}
                  aria-pressed={kind === key}
                  onClick={() => {
                    if (key !== kind) sessions.clear();
                    choose(key);
                  }}
                >
                  {tabs[key].title}
                </button>
              ))}
            </div>
            <button
              className="bare"
              aria-label="刷新本机记录"
              title="刷新本机记录"
              onClick={() => {
                sessions.clear();
                refresh((r) => r + 1);
              }}
            >
              <RefreshCw />
            </button>
          </div>
        </div>
      }
    >
      <div className="analysisPicker">
        <div className="row">
          <small className="grow">{tab.purpose}</small>
          <AgentEntry />
          <button
            className="bare"
            onClick={() => {
              close();
              nav(tab.page);
            }}
          >
            前往{pages[tab.page][0]}
            <ArrowUpRight />
          </button>
        </div>
        {notice}
        {data?.length === 0 && <p role="status">{tab.empty}</p>}
        {data?.map((item) => {
          const { title, note, metric, failed } = describe(item, names);
          const button = (
            <button
              key={JSON.stringify(item.source)}
              className="analysisChoice"
              onClick={(e) => {
                e.currentTarget.focus({ preventScroll: true });
                select(item.source);
              }}
            >
              <span>
                <b title={title}>{title}</b>
                <small title={note}>{note}</small>
              </span>
              <span className={failed ? "bad" : ""}>{metric}</span>
              <ChevronRight />
            </button>
          );
          return "session" in item
            ? sessions.row(item.session, button)
            : button;
        })}
        <small>摘要在本机脱敏。发送给模型前需要确认，API 调用可能收费。</small>
      </div>
      {selected && (
        <BriefPanel source={selected} close={() => select(undefined)} />
      )}
      {sessions.panel}
    </Panel>
  );
}
