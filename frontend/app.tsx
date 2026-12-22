import { useEffect, useState } from "react";
import { Accounts } from "./Accounts";
import { logo } from "./common";
import {
  LayoutDashboard,
  Boxes,
  Server,
  Layers,
  Activity,
  Plus,
  RefreshCw,
  ChevronRight,
  Check,
  Monitor,
  Users,
} from "lucide-react";
import { api } from "./desktop";

import { createRoot } from "react-dom/client";
import "./style.css";
import { useDesktop } from "./useDesktop";
import { ProviderList } from "./ProviderList";
import { QuickAdd } from "./QuickAdd";
import { Overview } from "./Overview";
import { Models } from "./Models";
import { Gateway } from "./Gateway";
import { Clients } from "./Clients";
import { Usage } from "./Usage";
import { ProviderDialog } from "./ProviderDialog";
const pages = [
  "概览",
  "供应商与账号",
  "模型库",
  "本地网关",
  "任务与用量",
  "客户端接入",
  "供应商与账号",
];
const icons = [
  LayoutDashboard,
  Boxes,
  Layers,
  Server,
  Activity,
  Monitor,
  Users,
];
function App() {
  const ui = useDesktop();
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
  const [catalog, browse] = useState(false);
  useEffect(() => {
    if (page !== 1) browse(false);
  }, [page]);
  useEffect(() => {
    browse(false);
  }, [rows.length]);
  const picking = page === 1 && (catalog || !rows.length);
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
  const message = error && <div className="error">{error}</div>;
  return (
    <div className="shell">
      <aside>
        <div className="brand">
          <span>
            <Layers />
          </span>
          SeikoGW
        </div>
        {[5, 0, 1, 2, 4, 3].map((i) => {
          const n = pages[i];
          const Icon = icons[i];
          return (
            <div className={i === 3 ? "bottom" : ""} key={n}>
              {i === 1 && <label>配置</label>}
              {i === 4 && <label>监控</label>}
              <button
                className={
                  page === i || (i === 1 && page === 6) ? "selected" : ""
                }
                onClick={() => nav(i)}
              >
                <Icon />
                {n}
              </button>
            </div>
          );
        })}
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
          <span>个人空间</span>
          <ChevronRight />
          {pages[page]}
          <div className="grow" />
          <button
            title="从 SQLite 重新加载；运行中将刷新上游池"
            disabled={busy}
            onClick={() => run(() => api().Reload(), "配置已刷新")}
          >
            <RefreshCw className={busy ? "spin" : ""} />
          </button>
        </header>
        <section key={page}>
          <div className="body">
            {!modal && message}
            {page !== 0 && (
              <div className="section title">
                <h1>{pages[page]}</h1>
                {(page === 1 || page === 6) && !picking && primary}
              </div>
            )}
            {page === 0 && (
              <Overview {...ui} primary={primary} list={list} quick={quick} />
            )}
            {(page === 1 || page === 6) && !picking && (
              <div className="sources">
                <button aria-pressed={page === 1} onClick={() => nav(1)}>
                  供应商
                </button>
                <button aria-pressed={page === 6} onClick={() => nav(6)}>
                  <Users />
                  账号与额度
                </button>
              </div>
            )}
            {page === 1 &&
              (picking ? (
                quick
              ) : (
                <>
                  <p>展开管理密钥，切到账号可指定网关使用的密钥。</p>
                  {list}
                </>
              ))}
            {page === 2 && <Models {...ui} empty={empty} />}
            {page === 3 && <Gateway {...ui} picker={picker} empty={empty} />}
            {page === 4 && <Usage {...ui} />}
            {page === 6 && <Accounts {...ui} />}
            {page === 5 &&
              (rows.length ? <Clients {...ui} picker={picker} /> : empty)}
          </div>
        </section>
      </main>
      {modal && <ProviderDialog {...ui} initial={modal} />}
      {toast && (
        <div className="toast">
          <Check />
          {toast}
        </div>
      )}
    </div>
  );
}
createRoot(document.getElementById("root")!).render(<App />);
