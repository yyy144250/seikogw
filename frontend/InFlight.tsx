import { purposeName } from "./purpose";
import { useEffect, useState } from "react";
import { Activity, ArrowUpRight } from "lucide-react";
import { api } from "./desktop";
import { clientName } from "./activity";
import { stage, seconds, type LiveSnapshot } from "./liveRequests";
import type { Call } from "./history";
import { isDemo } from "./remoteTask";
import "./styles/inFlight.css";

export function InFlight({ open }: { open: (r: Call) => void }) {
  const [view, set] = useState<LiveSnapshot>();
  const [error, fail] = useState(false);
  const [missing, miss] = useState("");
  const [expanded, expand] = useState(false);
  useEffect(() => {
    let active = true,
      timer = 0,
      reading = false;
    async function read() {
      if (!active || reading || document.hidden) return;
      reading = true;
      try {
        const next = await api().LiveRequests();
        if (active) {
          set(next);
          fail(false);
        }
      } catch {
        if (active) fail(true);
      } finally {
        reading = false;
        if (active && !document.hidden) timer = window.setTimeout(read, 1200);
      }
    }
    function change() {
      clearTimeout(timer);
      void read();
    }
    document.addEventListener("visibilitychange", change);
    void read();
    return () => {
      active = false;
      clearTimeout(timer);
      document.removeEventListener("visibilitychange", change);
    };
  }, []);
  const last = view?.LastID;
  async function latest() {
    if (!last) return;
    try {
      const row = (await api().Activity({ ID: last })).Rows?.[0];
      if (row) {
        miss("");
        open(row);
        return;
      }
    } catch {}
    miss(last);
  }
  const rows = view?.Calls ?? [];
  if (error) return <small role="status">实时状态暂不可用，正在重试</small>;
  if (!view) return null;
  return (
    <div
      className="liveStrip"
      id="live-requests"
      role="region"
      aria-label="桌面网关实时请求"
    >
      <div className="liveHeader">
        <Activity aria-hidden="true" />
        <strong>
          {view.Total ? "进行中 · " + view.Total : "暂无进行中请求"}
        </strong>
        {last && missing === last && (
          <small role="status">暂未读到记录，稍后重试</small>
        )}
        {last && (
          <button className="bare" onClick={latest}>
            刚结束的请求 <ArrowUpRight />
          </button>
        )}
      </div>
      {!!rows.length && (
        <div className="liveList">
          {rows.slice(0, expanded ? undefined : 3).map((c) => {
            const title = c.Upstream || c.Model;
            const source =
              c.SourceKind === "subscription"
                ? "订阅"
                : c.Provider > 0
                  ? "供应商 #" + c.Provider
                  : "";
            const intensity = ["unknown", "unset", "other", ""].includes(
              c.Effort,
            )
              ? ""
              : "入口 " + c.Effort;
            const meta = [
              isDemo(c.Model) ? "模拟自检" : clientName(c.Client),
              purposeName(c.Purpose),
              source,
              intensity,
            ]
              .filter(Boolean)
              .join(" · ");
            return (
              <div key={c.ID} className="liveLine">
                <div>
                  <b title={title}>{title}</b>
                  <small title={meta}>{meta}</small>
                </div>
                <div>
                  <span>{stage(c)}</span>
                  <small>
                    {[
                      c.Attempts > 0 ? "第 " + c.Attempts + " 次尝试" : "",
                      c.FirstMS > 0 ? "首段 " + seconds(c.FirstMS) : "",
                    ]
                      .filter(Boolean)
                      .join(" · ")}
                  </small>
                </div>
                <time>{seconds(Date.now() - c.At)}</time>
              </div>
            );
          })}
        </div>
      )}
      {rows.length > 3 && (
        <button
          className="bare"
          aria-expanded={expanded}
          onClick={() => expand(!expanded)}
        >
          {expanded ? "收起" : "显示 " + rows.length + " 条明细"}
        </button>
      )}
      {view.Total > rows.length && (
        <small>另有 {view.Total - rows.length} 条仅计数</small>
      )}
    </div>
  );
}
