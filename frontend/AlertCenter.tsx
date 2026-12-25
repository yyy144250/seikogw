import { Navigate } from "./Advice";
import { useContext } from "react";
import { createPortal } from "react-dom";
import { useEffect, useState } from "react";
import { Bell, BellOff } from "lucide-react";
import { Panel } from "./Panel";
import { Sample } from "./Explore";
import { Switch } from "./common";
import { api } from "./desktop";
import {
  alertSnapshot,
  categories,
  activeAlerts,
  type AlertPage,
  type Alert,
  type Category,
  type Preferences,
} from "./alerts";
import { purposeName } from "./purpose";
import "./styles/alerts.css";

const key = "seiko.alerts.v1";
const muted = new Map<string, number>();
function read(): Preferences {
  try {
    const value = JSON.parse(localStorage.getItem(key) || "{}");
    return {
      silent: value.silent === true,
      disabled: Array.isArray(value.disabled) ? value.disabled : [],
    };
  } catch {
    return {};
  }
}
function usePreferences() {
  const [prefs, set] = useState(read);
  useEffect(() => {
    const update = () => set(read());
    window.addEventListener(key, update);
    return () => window.removeEventListener(key, update);
  }, []);
  return prefs;
}
export function AlertSettings() {
  const prefs = usePreferences();
  const [error, fail] = useState(false);
  function save(next: Preferences) {
    try {
      localStorage.setItem(key, JSON.stringify(next));
      window.dispatchEvent(new Event(key));
      fail(false);
    } catch {
      fail(true);
    }
  }
  return (
    <article className="alertSettings">
      <h2>应用内提醒</h2>
      <p>在窗口右上角查看近期异常。仅在本机显示，不发送系统通知。</p>
      <div className="row">
        <span className="grow">全部静默</span>
        <Switch
          label="全部静默"
          on={!!prefs.silent}
          toggle={() => save({ ...prefs, silent: !prefs.silent })}
        />
      </div>
      {!prefs.silent &&
        (Object.keys(categories) as Category[]).map((k) => {
          const off = prefs.disabled || [];
          return (
            <div key={k} className="row">
              <span className="grow">{categories[k]}</span>
              <Switch
                label={categories[k]}
                on={!off.includes(k)}
                toggle={() =>
                  save({
                    ...prefs,
                    disabled: off.includes(k)
                      ? off.filter((x) => x !== k)
                      : [...off, k],
                  })
                }
              />
            </div>
          );
        })}
      {error && <small role="alert">无法保存到本机</small>}
    </article>
  );
}
export function Alerts({
  settings,
  live,
}: {
  settings: () => void;
  live: () => void;
}) {
  const prefs = usePreferences();
  const nav = useContext(Navigate);
  const [open, show] = useState(false);
  const [items, set] = useState<Alert[]>([]);
  const [error, fail] = useState(false);
  const [stamp, refresh] = useState(0);
  useEffect(() => {
    if (prefs.silent) {
      set([]);
      return;
    }
    let stopped = false,
      busy = false,
      timer = 0;
    let cache: AlertPage = { Snapshot: 0, Items: [] };
    async function load() {
      if (stopped || busy || document.hidden) return;
      busy = true;
      try {
        const [page, flight] = await Promise.all([
          api().RecentAlerts(alertSnapshot(cache, Date.now())),
          api().LiveRequests(),
        ]);
        if (stopped) return;
        if (page) cache = page;
        const now = Date.now();
        for (const [k, v] of muted) if (v <= now) muted.delete(k);
        const slow: Alert[] = (flight.Calls || [])
          .filter((c) => c.Stage === "waiting" && now - c.At >= 30000)
          .map((c) => ({
            Key: c.ID,
            At: c.At,
            Request: "",
            Model: c.Model,
            Purpose: c.Purpose || "",
            Title: "请求已超过 30 秒，仍在等待上游",
            Count: 1,
            Category: "wait",
          }));
        // Keep a nested request visible until the user closes it.
        if (open && document.querySelectorAll("dialog[open]").length > 1)
          return;
        set(activeAlerts([...cache.Items, ...slow], prefs, now, muted));
        fail(false);
      } catch {
        if (!stopped) fail(true);
      } finally {
        busy = false;
        if (!stopped && !document.hidden)
          timer = window.setTimeout(load, 15000);
      }
    }
    function resume() {
      clearTimeout(timer);
      void load();
    }
    document.addEventListener("visibilitychange", resume);
    void load();
    return () => {
      stopped = true;
      clearTimeout(timer);
      document.removeEventListener("visibilitychange", resume);
    };
  }, [prefs, stamp, open]);
  function silence(a: Alert) {
    muted.set(a.Key, Date.now() + 600000);
    set(items.filter((v) => v.Key !== a.Key));
  }
  return (
    <>
      <button
        className="bellButton"
        title="近期提醒"
        aria-label={"近期提醒 · " + items.length}
        onClick={() => {
          refresh((v) => v + 1);
          show(true);
        }}
      >
        {prefs.silent ? <BellOff /> : <Bell />}
        {!!items.length && <i />}
      </button>
      {open &&
        createPortal(
          <Navigate.Provider
            value={
              nav &&
              ((n) => {
                show(false);
                nav(n);
              })
            }
          >
            <Panel title="近期提醒" close={() => show(false)}>
              <div className="row">
                <small className="grow">
                  {prefs.silent
                    ? "已静默"
                    : "近 10 分钟内最近 300 条记录和当前等待。历史提醒可能已恢复。"}
                </small>
                <button
                  onClick={() => {
                    show(false);
                    settings();
                  }}
                >
                  提醒设置
                </button>
              </div>
              {error && !prefs.silent ? (
                <p role="alert">更新失败，已有提醒可能过期。</p>
              ) : (
                !items.length && (
                  <p>
                    {prefs.silent ? "可在设置中开启。" : "暂无需要处理的提醒。"}
                  </p>
                )
              )}
              {items.map((a) => (
                <div key={a.Key} className="row alertItem">
                  <div className="grow">
                    <b>
                      {a.Title}
                      {a.Count > 1 ? " · " + a.Count + " 次" : ""}
                    </b>
                    <small>
                      {new Date(a.At).toLocaleTimeString()} ·{" "}
                      {purposeName(a.Purpose)} · {a.Model}
                    </small>
                  </div>
                  {a.Request ? (
                    <Sample id={a.Request}>查看请求</Sample>
                  ) : (
                    <button
                      onClick={() => {
                        show(false);
                        live();
                      }}
                    >
                      查看进行中
                    </button>
                  )}
                  <button className="bare" onClick={() => silence(a)}>
                    静默 10 分钟
                  </button>
                </div>
              ))}
            </Panel>
          </Navigate.Provider>,
          document.body,
        )}
    </>
  );
}
