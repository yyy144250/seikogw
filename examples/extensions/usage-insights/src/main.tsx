import {
  seiko,
  SeikoError,
  type Period,
  type UsageSummary,
} from "@seikogw/extension-sdk";
import { useEffect, useState } from "react";
import { createRoot } from "react-dom/client";
import { Report } from "./Report";
import "./styles.css";

const periods = [
  ["today", "今天"],
  ["7d", "近 7 天"],
  ["30d", "近 30 天"],
] as const;

function App() {
  const [period, select] = useState<Period>("today");
  const [revision, refresh] = useState(0);
  const [summary, setSummary] = useState<UsageSummary>();
  const [error, setError] = useState("");
  const loading = !summary && !error;

  useEffect(() => {
    const apply = (theme: string) => {
      document.documentElement.dataset.theme = theme;
    };
    let active = true;
    let unsubscribe: (() => void) | undefined;
    seiko
      .ready()
      .then(() => {
        if (!active) return;
        apply(seiko.theme);
        unsubscribe = seiko.onThemeChange(apply);
      })
      .catch(() => {
        // The query below reports connection failures, including a handshake timeout.
      });
    return () => {
      active = false;
      unsubscribe?.();
    };
  }, []);

  useEffect(() => {
    const controller = new AbortController();
    const { signal } = controller;
    seiko.usage
      .summary({ period }, { signal })
      .then((value) => {
        if (!signal.aborted) setSummary(value);
      })
      .catch((reason: unknown) => {
        if (!signal.aborted)
          setError(
            reason instanceof SeikoError
              ? reason.message
              : "暂时无法读取汇总。",
          );
      });
    return () => controller.abort();
  }, [period, revision]);

  function load(p: Period) {
    setSummary(undefined);
    setError("");
    select(p);
    refresh((n) => n + 1);
  }

  return (
    <main>
      <header>
        <h1>用量洞察</h1>
        <div className="controls">
          <div className="periods" role="group" aria-label="用量时段">
            {periods.map(([value, label]) => (
              <button
                key={value}
                type="button"
                aria-pressed={period === value}
                onClick={() => {
                  if (period !== value) load(value);
                }}
              >
                {label}
              </button>
            ))}
          </div>
          <button
            type="button"
            disabled={loading}
            className="refresh"
            onClick={() => load(period)}
          >
            <svg
              aria-hidden="true"
              viewBox="0 0 24 24"
              width="15"
              height="15"
              fill="none"
              stroke="currentColor"
              strokeWidth="1.9"
              strokeLinecap="round"
              strokeLinejoin="round"
            >
              <path d="M20 10a8 8 0 1 0 0 5M20 4v6h-6" />
            </svg>
            刷新
          </button>
        </div>
      </header>
      {error ? (
        <section role="alert" className="state">
          <h2>未能读取本机用量</h2>
          <p>{error}</p>
          <p>检查扩展授权或重新加载后再试。</p>
        </section>
      ) : summary ? (
        <Report data={summary} />
      ) : (
        <section className="state" role="status">
          正在读取本机网关记录…
        </section>
      )}
    </main>
  );
}

createRoot(document.getElementById("root")!).render(<App />);
