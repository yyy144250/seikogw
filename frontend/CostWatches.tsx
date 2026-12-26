import { useState } from "react";
import { ArrowRight, History, RefreshCw } from "lucide-react";
import { api } from "./desktop";
import { useReport, selectView } from "./Explore";
import { Page } from "./navigation";

import { checkHint, readWatch, type CostWatch } from "./costCheck";
import { targetLabel } from "./contextCoach";
import { targetChange } from "./contextMetrics";

export function CostWatches({
  nav,
  refresh,
}: {
  nav: (page: typeof Page.sessions) => void;
  refresh: number;
}) {
  const { data } = useReport(["cost-watches", refresh], () =>
    api().CostWatches(),
  );
  const [key, choose] = useState<string>();
  const [expanded, show] = useState<string>();
  const item = data?.find((w) => w.Key === key) ?? data?.[0];
  if (!item || !data) return null;
  const marker = JSON.stringify([item.Key, item.CutAt, item.Target]);
  const visible = expanded === marker;
  const label = (w: CostWatch) =>
    (targetLabel(w.Target) ? targetLabel(w.Target) + " · " : "") +
    (w.Name || "会话 " + w.Key.slice(0, 8)) +
    " · " +
    new Date(w.CutAt).toLocaleString() +
    " 开始";
  return (
    <div className="row costWatches">
      <History aria-hidden />
      <b>正在观察 · {data.length}</b>
      {data.length === 1 ? (
        <small className="grow" title={label(item)}>
          {label(item)}
        </small>
      ) : (
        <select
          className="grow"
          aria-label="选择已标记的会话"
          value={item.Key}
          onChange={(e) => {
            show(undefined);
            choose(e.target.value);
          }}
        >
          {data.map((w) => (
            <option key={w.Key} value={w.Key}>
              {label(w)}
            </option>
          ))}
        </select>
      )}
      <button
        className="watchPeek"
        aria-expanded={visible}
        onClick={() => show(visible ? undefined : marker)}
      >
        {visible ? "收起变化" : "看变化"}
      </button>
      <button
        className="bare"
        onClick={() => {
          selectView("session-request", { Key: item.Key });
          nav(Page.sessions);
        }}
      >
        复查消耗 <ArrowRight />
      </button>
      {visible && <WatchSummary key={marker} item={item} />}
    </div>
  );
}

function WatchSummary({ item }: { item: CostWatch }) {
  const [revision, refresh] = useState(0);
  const { data, notice } = useReport(
    [item.Key, item.Target, item.CutAt, revision],
    async () => ({
      check: await readWatch(api(), item),
      at: new Date().toLocaleTimeString(),
    }),
  );
  const c = data?.check;
  const change = c && targetChange(c);
  return (
    <div className="row watchSummary">
      <div role="status" className="grow">
        {!data ? (
          notice
        ) : !c ? (
          "标记已清除或变更，请刷新概览。"
        ) : (
          <>
            {change && (
              <strong>
                {targetLabel(c.Target)}
                {change}
              </strong>
            )}
            <p>{checkHint(c)}</p>
            <small>
              最近核对 {data.at}
              {c.State === "ready" &&
                " · 调整前 " +
                  c.Before.Samples +
                  " 次，调整后 " +
                  c.After.Samples +
                  " 次"}
              {c.Limited && " · 未核实账号，仅核对输入和体积"}
            </small>
          </>
        )}
      </div>
      <button
        className="bare"
        aria-label="刷新变化"
        onClick={() => refresh((n) => n + 1)}
      >
        <RefreshCw />
      </button>
    </div>
  );
}
