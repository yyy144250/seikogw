import { Incidents } from "./Incidents";
import { Home } from './Home';
import { taskNotice } from "./runBudget";
import { Disclosure } from "./Disclosure";
import { UnifiedGroups } from "./UnifiedGroups";
import { Updates, useUpdates } from "./Updates";
import { NativeModels } from "./NativeModels";
import { useEffect, useState } from "react";
import { PlanGateway } from "./PlanGateway";
import { Accounts } from "./Accounts";
import { logo } from "./common";
import {
  Network,
  ListChecks,
  GitBranch,
  Layers,
  Plus,
  RefreshCw,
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
import { Settings } from "./Settings";
import { Routes } from "./routes";
import { Models, Discovery } from "./Models";
import { Gateway } from "./Gateway";
import { ClientActivity } from "./ClientActivity";
import { Clients } from "./Clients";
import { BatchChecks } from "./BatchChecks";
import { ProviderHealth } from "./ProviderHealth";
import { ProviderDialog } from "./ProviderDialog";
import { groups, pages, Page } from "./navigation";
import { lazy, Suspense } from "react";
import { Navigate } from "./Advice";
const Usage = lazy(() => import("./Usage").then(({ Usage }) => ({ default: Usage })));
const Devices = lazy(() => import("./Devices").then(({ Devices }) => ({ default: Devices })));
const RunCenter = lazy(() => import("./RunCenter").then(({ RunCenter }) => ({ default: RunCenter })));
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
      <aside>
        <div className="brand">
          <span>
            <Layers />
          </span>
          SeikoGW
        </div>
        {groups.map(([name, ids]) => (
          <div key={name}>
            <label>{name}</label>
            {ids.map((i) => {
              const [n, Icon] = pages[i];
              return (
                <div key={n}>
                  <button
                    aria-current={page === i ? "page" : undefined}
                    className={page === i ? "selected" : ""}
                    onClick={() => nav(i)}
                  >
                    <Icon />
                    {n}
                    {i === 8 && pending > 0 && (
                      <small role="status">待处理 {pending}</small>
                    )}
                  </button>
                </div>
              );
            })}
          </div>
        ))}
        <button className="status" onClick={() => nav(3)}>
          <em className={running && state?.Active ? "green" : ""} />
          <div>
            网关{status}
            <small>{state?.Address || "127.0.0.1:" + port}</small>
          </div>
        </button>
      </aside>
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
                <h1>{pages[page][0]}</h1>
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
            {page===Page.projects&&<Suspense fallback={<p>正在加载项目…</p>}><Projects names={new Map(rows.map(p=>[p.ID,p.Name]))}/></Suspense>}
            {page===Page.diagnostics&&<Incidents names={new Map(rows.map(p=>[p.ID,p.Name]))}/>}
            {page === Page.home && <Home ui={ui}/>}
            {page === Page.bench && <Suspense fallback={<p>读取评测工具…</p>}><Bench /></Suspense>}
            {page === 10 && (
              <>
                <div className="sources">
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
                  <ProviderHealth
                    names={new Map(rows.map((p) => [p.ID, p.Name])).set(
                      -2,
                      "ChatGPT 订阅",
                    )}
                  />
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
            {page === 3 && <Gateway {...ui} picker={picker} empty={empty} />}
            {page === 4 && <Suspense fallback={<p>正在加载用量…</p>}><Usage {...ui} /></Suspense>}
            {page === 6 && <Accounts {...ui} />}
            {page === 7 && (
              <>
                <div className="sources" aria-label="设置分类">
                  {["通用", "备份与诊断", "账号迁移", "软件更新"].map(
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
                <Settings {...ui} category={settings} />
                <div hidden={settings !== "账号迁移"}>
                  <AccountTransfer {...ui} />
                </div>
              </>
            )}

            {page === Page.clients && <ClientActivity ui={ui} />}
            {page === 5 &&
              (rows.length || running || ui.directory.length ? (
                <Clients {...ui} picker={picker} />
              ) : (
                <>
                  <article>
                    <button onClick={() => nav(1)}>
                      授权 ChatGPT 订阅网关
                    </button>
                    <NativeModels ui={ui} />
                  </article>
                  {empty}
                </>
              ))}
          </div>
        </PageSection>
      </main>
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
