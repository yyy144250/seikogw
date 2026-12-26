import { Incidents } from "./Incidents";
import { Home } from './Home';
import { taskNotice } from "./runBudget";
import { Disclosure } from "./Disclosure";
import { UnifiedGroups } from "./UnifiedGroups";
import { Updates, useUpdates } from "./Updates";
import { useEffect, useState } from "react";
import { PlanGateway } from "./PlanGateway";
import { logo } from "./common";
import {
  Network,
  ListChecks,
  GitBranch,
  Plus,
  RefreshCw,
  Sparkles,
  ChevronRight,
  Check,
  Settings as Gear,
} from "lucide-react";
import { api } from "./desktop";

import { createRoot } from "react-dom/client";
import "./style.css";
import { PageSection } from "./PageSection";
import { ChevronLeft } from "lucide-react";
import { useDesktop } from "./useDesktop";
import { ProviderList } from "./ProviderList";
import { QuickAdd } from "./QuickAdd";
import { AccountTransfer } from "./AccountTransfer";
import { Alerts } from "./AlertCenter";
import { useExtensions } from "./useExtensions";
import { Settings } from "./Settings";
import { Routes } from "./routes";
import { Models, Discovery } from "./Models";
import { Clients } from "./Clients";
import { BatchChecks } from "./BatchChecks";
import { ProviderDialog } from "./ProviderDialog";
import { CommandPalette } from "./CommandPalette";
import { Sidebar } from "./Sidebar";
import { pages, Page, related } from "./navigation";
import { lazy, Suspense } from "react";
import { Navigate } from "./Advice";
const AgentAccess = lazy(() => import("./AgentSettings"));
const ExtensionCenter = lazy(() => import("./ExtensionCenter").then(({ ExtensionCenter }) => ({ default: ExtensionCenter })));
const Accounts = lazy(() => import("./Accounts").then(({ Accounts }) => ({ default: Accounts })));
const ProviderHealth = lazy(() => import("./ProviderHealth").then(({ ProviderHealth }) => ({ default: ProviderHealth })));
const Gateway = lazy(() => import("./Gateway").then(({ Gateway }) => ({ default: Gateway })));
const Usage = lazy(() => import("./Usage").then(({ Usage }) => ({ default: Usage })));
const Devices = lazy(() => import("./Devices").then(({ Devices }) => ({ default: Devices })));
const RunCenter = lazy(() => import("./RunCenter").then(({ RunCenter }) => ({ default: RunCenter })));
const Sessions = lazy(() => import("./Sessions"));
const AnalysisPicker = lazy(() => import("./AnalysisPicker"));
const Projects=lazy(()=>import("./Portfolio").then(({Projects})=>({default:Projects})));
const Bench = lazy(() => import("./bench/Bench").then(({ Bench }) => ({ default: Bench })));
function App() {
  const ui = useDesktop();
  const updates = useUpdates();
  const {
    page,
    state,
    error,
    busy,
    modal,
    id,
    port,
    toast,
    rows,
    running,
    run,
    choose,
    nav,

    status,
  } = ui;
  const pending = state?.Runs?.filter(taskNotice).length || 0;
  const picker = (
    <div className="sources" aria-label="供应商">
      {rows.map((p) => (
        <button
          key={p.ID}
          disabled={busy || !p.Enabled}
          aria-pressed={p.ID === id}
          onClick={() => choose(p.ID)}
        >
          {logo(p.URL)}
          {p.Name}
          {!p.Enabled && " · 已停用"}
        </button>
      ))}
    </div>
  );
  const [settings, category] = useState("通用");
  const manageExtensions = () => { category("扩展"); nav(Page.settings); };
  const extensions = useExtensions(manageExtensions);
  const [analysis, showAnalysis] = useState(false);
  const openAnalysis = () => showAnalysis(true);
  const providers = new Map(rows.map(p => [p.ID, p.Name])).set(-2, "ChatGPT 订阅");
  const [testing, test] = useState(false);
  const [catalog, browse] = useState(false);
  useEffect(() => {
    if (page !== 10) test(false);
    if (page !== 1) browse(false);
  }, [page]);
  useEffect(() => {
    browse(false);
  }, [rows.length]);
  const picking = page === 1 && catalog;
  const primary = (
    <button
      className="primary"
      onClick={() => {
        nav(1);
        browse(true);
      }}
    >
      <Plus />
      添加供应商
    </button>
  );
  const list = <ProviderList {...ui} />;
  const quick = <QuickAdd {...ui} back={() => browse(false)} />;
  const empty = (
    <article>
      <p>先添加一家供应商，再在客户端行选择模型并接入。</p>
      {primary}
    </article>
  );
  const message = error && <div className="error" role="alert">{error}</div>;
  return (
    <Navigate.Provider value={nav}><div className="shell">
      <Sidebar extensions={extensions.entries} manageExtensions={manageExtensions}
        page={page}
        nav={nav}
        pending={pending}
        active={!!(running && state?.Active)}
        status={status}
        address={state?.Address || "127.0.0.1:" + port}
      />
      <main>
        <header>
          <button
            aria-label="返回上一页"
            aria-keyshortcuts="Meta+["
            title={ui.backPage === undefined ? "暂无可返回的页面" : "返回" + pages[ui.backPage][0] + " (⌘[)"}
            disabled={ui.backPage === undefined || busy}
            onClick={ui.back}
          >
            <ChevronLeft />
          </button>
          <span>个人空间</span>
          <ChevronRight />
          {pages[page][0]}
          <div className="grow" />
          <button className="openAnalysis" title="选择本机数据，复制给 Agent 或用自己的模型分析"
            aria-haspopup="dialog" onClick={openAnalysis}>
            <Sparkles /> AI 分析
          </button>
          <CommandPalette extensions={extensions.entries} manageExtensions={manageExtensions} openAnalysis={openAnalysis} nav={nav} busy={busy} />
          {updates.result?.Available && (
            <button
              className="updateLink"
              onClick={() => {
                category("软件更新");
                nav(7);
              }}
            >
              发现新版本 {updates.result.Latest}
            </button>
          )}
          <button
            title="从 SQLite 重新加载；运行中将刷新上游池"
            disabled={busy}
            onClick={() => run(() => api().Reload(), "配置已刷新")}
          >
            <RefreshCw className={busy ? "spin" : ""} />
          </button>
          <Alerts
            settings={() => { category("通用"); nav(Page.settings); }}
            live={ui.revealLive}
          />
          <button
            title="设置"
            aria-label="设置"
            aria-pressed={page === 7}
            onClick={() => nav(7)}
          >
            <Gear />
          </button>
        </header>
        <PageSection key={page} page={page}>
          <div className="body">
            {!modal && message}
            {
              <div className="section title">
                <h1 className="grow">{pages[page][0]}</h1>
                {!picking && related[page]?.map((target) => (
                  <button key={target} onClick={() => nav(target)}>
                    {pages[target][0]}
                  </button>
                ))}
                {page === 1 && !picking && primary}
                {page === 8 && (
                  <button onClick={() => nav(9)}>
                    <Network />
                    设备共享
                  </button>
                )}
                {page === 9 && (
                  <button onClick={() => nav(8)}>
                    <ListChecks />
                    任务中心
                  </button>
                )}
                {page === 4 && (
                  <button onClick={() => nav(6)}>查看账号额度</button>
                )}
                {page === 6 && (
                  <button onClick={() => nav(1)}>管理供应商与授权</button>
                )}
                {page === 5 && (
                  <button onClick={() => nav(2)}>管理可用模型</button>
                )}
                {page === 2 && (
                  <button onClick={() => nav(5)}>分配给客户端</button>
                )}
              </div>
            }
            {page === Page.sessions && <Suspense fallback={<p>正在加载会话…</p>}><Sessions /></Suspense>}
            {page===Page.projects&&<Suspense fallback={<p>正在加载项目…</p>}><Projects names={new Map(rows.map(p=>[p.ID,p.Name]))}/></Suspense>}
            {page===Page.diagnostics&&<Incidents names={new Map(rows.map(p=>[p.ID,p.Name]))}/>}
            {page === Page.home && <Home ui={ui}/>}
            {page === Page.bench && <Suspense fallback={<p>读取评测工具…</p>}><Bench /></Suspense>}
            {page === 10 && (
              <>
                <div className="sources pageTabs">
                  <button aria-pressed={!testing} onClick={() => test(false)}>
                    健康报告
                  </button>
                  <button aria-pressed={testing} onClick={() => test(true)}>
                    质量抽查
                  </button>
                </div>
                {testing ? (
                  <>
                    <BatchChecks directory={ui.directory} />
                    <Discovery {...ui} empty={empty} />
                  </>
                ) : (
                  <Suspense fallback={<p>正在加载供应商健康…</p>}>
                    <ProviderHealth names={providers} />
                  </Suspense>
                )}
              </>
            )}
            {page === 9 && <Suspense fallback={<p>正在加载设备…</p>}><Devices {...ui} /></Suspense>}
            {page === 8 && <Suspense fallback={<p>正在加载任务…</p>}><RunCenter {...ui} /></Suspense>}
            {page === 0 && (
              <>
                <UnifiedGroups {...ui} />
                <Disclosure
                  icon={GitBranch}
                  title="独立别名路由"
                  open={state?.Route === -1}
                  meta={String(state?.Routes?.length ?? 0) + " 条线路"}
                >
                  <p>
                    单独启动后按别名转发。要让客户端在统一模型库中选用路由，请使用上方的路由组。
                  </p>
                  <Routes
                    rules={state?.Routes ?? []}
                    providers={rows}
                    running={!!running}
                    model={ui.model}
                    id={id}
                    port={Number(port)}
                    run={run}
                  />
                </Disclosure>
              </>
            )}
            {page === 1 &&
              (picking ? (
                quick
              ) : (
                <>
                  <PlanGateway {...ui} />
                  <h2 className="providerHeading">API 供应商</h2>
                  {list}
                </>
              ))}
            {page === 2 && <Models {...ui} empty={empty} />}
            {page === 3 && <Suspense fallback={<p>正在加载网关…</p>}><Gateway {...ui} picker={picker} empty={empty} /></Suspense>}
            {page === 4 && <Suspense fallback={<p>正在加载用量…</p>}><Usage {...ui} /></Suspense>}
            {page === 6 && <Suspense fallback={<p>正在加载账号…</p>}><Accounts {...ui} /></Suspense>}
            {page === 7 && (
              <>
                <div className="sources pageTabs" aria-label="设置分类">
                  {["通用", "Agent 数据", "扩展", "备份与诊断", "账号迁移", "软件更新"].map(
                    (label) => (
                      <button
                        key={label}
                        aria-pressed={settings === label}
                        onClick={() => category(label)}
                      >
                        {label}
                      </button>
                    ),
                  )}
                </div>
                {settings === "软件更新" && <Updates updates={updates} />}
                {settings === "Agent 数据" && <Suspense fallback={<p>正在打开 Agent 数据…</p>}><AgentAccess /></Suspense>}
                {settings === "扩展" && <Suspense fallback={<p>正在打开扩展管理…</p>}><ExtensionCenter host={extensions} /></Suspense>}
                <Settings {...ui} category={settings} />
                <div hidden={settings !== "账号迁移"}>
                  <AccountTransfer {...ui} />
                </div>
              </>
            )}

            {page === Page.clients && <Clients {...ui} picker={picker} />}
          </div>
        </PageSection>
      </main>
      {analysis && (
        <Suspense fallback={<div className="toast" role="status">正在打开 AI 分析…</div>}>
          <AnalysisPicker names={providers} close={() => showAnalysis(false)} nav={nav} />
        </Suspense>
      )}
      {modal && <ProviderDialog {...ui} initial={modal} />}
      {toast && (
        <div className="toast" role="status">
          <Check />
          {toast}
        </div>
      )}
    </div></Navigate.Provider>
  );
}
createRoot(document.getElementById("root")!).render(<App />);
