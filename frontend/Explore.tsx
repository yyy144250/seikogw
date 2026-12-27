import { useState, useLayoutEffect, useEffect, type ReactNode } from "react";
import { RefreshCw } from "lucide-react";
import { api } from "./desktop";
import { RequestDetail } from "./RequestDetail";
import type { Call } from "./history";
import "./styles/explore.css";
export type Range = { From: number; Until: number };
export type Span = { period: string; start?: string; end?: string };
export function bounds(s: Span, now = new Date()): Range {
  const d = new Date(now);
  d.setHours(0, 0, 0, 0);
  const date = (v?: string) => new Date((v || "") + "T00:00:00");
  if (s.period === "自定义") {
    const b = date(s.end);
    return { From: +date(s.start), Until: b.setDate(b.getDate() + 1) };
  }
  if (s.period === "24 小时") return { From: +now - 86400000, Until: +now };
  const until = new Date(d);
  until.setDate(d.getDate() + 1);
  d.setDate(d.getDate() - ({ "7 天": 6, "30 天": 29 }[s.period] || 0));
  return { From: +d, Until: +until };
}
const memory = new Map<string, unknown>();
// Explicit report commands also update mounted tabs. Normal selectView calls
// remain next-visit only (e.g. consuming a one-shot session drill-down).
const mounted = new EventTarget();
export function activateViews(fields: Record<string, unknown>) {
  for (const [key, value] of Object.entries(fields)) memory.set(key, value);
  for (const key of Object.keys(fields)) mounted.dispatchEvent(new Event(key));
}
export function useView<T>(name: string, initial: T) {
  const [value, set] = useState<T>(() => (memory.get(name) as T) ?? initial);
  useLayoutEffect(() => {
    const sync = () => set(memory.get(name) as T);
    mounted.addEventListener(name, sync);
    return () => mounted.removeEventListener(name, sync);
  }, [name]);
  return [
    value,
    (v: T) => {
      memory.set(name, v);
      set(v);
    },
  ] as const;
}
export function selectView(name: string, value: unknown) {
  memory.set(name, value);
}
// Keep nested evidence panels open until the user returns to the report.
export function useProjectUpdates(reload: () => void) {
  useEffect(() => {
    let observer: MutationObserver | undefined;
    const check = () => {
      if (document.querySelector("dialog[open]")) return;
      observer?.disconnect();
      reload();
    };
    const changed = () => {
      observer?.disconnect();
      observer = new MutationObserver(check);
      observer.observe(document.body, {
        childList: true,
        subtree: true,
        attributes: true,
        attributeFilter: ["open"],
      });
      check();
    };
    window.addEventListener("project-updated", changed);
    return () => {
      observer?.disconnect();
      window.removeEventListener("project-updated", changed);
    };
  }, []);
}
export function useRange(key: string) {
  const [span, set] = useView<Span>(key, { period: "今天" });
  const [now, tick] = useState(() => new Date());
  useProjectUpdates(() => tick(new Date()));
  const q = bounds(span, now);
  const toolbar = (
    <div className="row rangeBar">
      <div className="sources grow">
        {["今天", "24 小时", "7 天", "30 天", "自定义"].map((period) => (
          <button
            key={period}
            aria-pressed={period === span.period}
            onClick={() => {
              set({ ...span, period });
              tick(new Date());
            }}
          >
            {period}
          </button>
        ))}
      </div>
      {span.period === "自定义" && (
        <>
          <input
            type="date"
            aria-label="开始日期"
            value={span.start || ""}
            onChange={(e) => set({ ...span, start: e.target.value })}
          />
          至
          <input
            aria-label="截止日期"
            type="date"
            value={span.end || ""}
            onChange={(e) => set({ ...span, end: e.target.value })}
          />
        </>
      )}
      <button
        className="bare"
        onClick={() => tick(new Date())}
        aria-label="刷新分析"
      >
        <RefreshCw />
      </button>
    </div>
  );
  return { q, toolbar, stamp: +now };
}

export function useReport<T>(
  key: unknown,
  fetch: () => Promise<T>,
  valid = true,
) {
  const id = JSON.stringify(key);
  const [state, set] = useState<{ id: string; data?: T; error?: string }>();
  useEffect(() => {
    if (!valid) return;
    let live = true;
    fetch().then(
      (data) => {
        if (live) set({ id, data });
      },
      () => {
        if (live) set({ id, error: "读取失败，请刷新重试。" });
      },
    );
    return () => {
      live = false;
    };
  }, [id, valid]);
  const current = valid && state?.id === id ? state : undefined;
  return {
    data: current?.data,
    notice: !current?.data && (
      <p role="status">
        {!valid
          ? "请选择完整且有效的日期范围。"
          : current?.error || "正在汇总本机记录…"}
      </p>
    ),
  };
}
export function Sample({ id, children }: { id: string; children?: ReactNode }) {
  const [row, set] = useState<Call>();
  const [error, fail] = useState(false);
  return (
    <>
      <button
        className="sampleLink"
        onClick={async () => {
          try {
            const r = (await api().Activity({ ID: id })).Rows[0];
            set(r);
            fail(!r);
          } catch {
            fail(true);
          }
        }}
      >
        {children || id.slice(0, 8) + " ↗"}
      </button>
      {error && <small>记录不可用</small>}
      {row && <RequestDetail row={row} close={() => set(undefined)} />}
    </>
  );
}
export function Figures({
  items,
}: {
  items: [string, ReactNode, ReactNode?][];
}) {
  return (
    <div className="figures">
      {items.map(([label, value, note]) => (
        <div key={label}>
          <small>{label}</small>
          <b>{value}</b>
          {note && <small>{note}</small>}
        </div>
      ))}
    </div>
  );
}
