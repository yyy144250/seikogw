import { useState } from "react";
import { ArrowRight, History } from "lucide-react";
import { api } from "./desktop";
import { useReport, selectView } from "./Explore";
import { Page } from "./navigation";

export type CostWatch = { Key: string; Name: string; CutAt: number };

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
  const item = data?.find((w) => w.Key === key) ?? data?.[0];
  if (!item || !data) return null;
  const label = (w: CostWatch) =>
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
          onChange={(e) => choose(e.target.value)}
        >
          {data.map((w) => (
            <option key={w.Key} value={w.Key}>
              {label(w)}
            </option>
          ))}
        </select>
      )}
      <button
        className="bare"
        onClick={() => {
          selectView("session-request", { Key: item.Key });
          nav(Page.sessions);
        }}
      >
        复查消耗 <ArrowRight />
      </button>
    </div>
  );
}
