import { useView } from "./Explore";
import { TaskReview } from "./ActivityPanel";
import { useState } from "react";
import type { Call } from "./history";
import { RequestDetail } from "./RequestDetail";
import { ActivityRows } from "./ActivityRows";
export function RequestList({
  hasEvents,
  rows,
  search,
  names,
}: {
  hasEvents: boolean;
  rows: Call[];
  search: (q: string) => void;
  names: Map<number, string>;
}) {
  const [limit, more] = useView("usage.requestLimit", 100);
  const [selected, open] = useState<Call>();
  return (
    <article>
      <h2>请求记录</h2>
      {!rows.length && (
        <p>
          {hasEvents
            ? "没有匹配的记录"
            : "通过网关发送一次请求后，这里会显示真实记录。不会保存提示词和模型回复。"}
        </p>
      )}
      <ActivityRows rows={rows.slice(0, limit)} open={open} />
      {selected && (
        <RequestDetail
          row={selected}
          taskAction={<TaskReview task={selected.Task} />}
          provider={names.get(selected.Provider)}
          session={search}
          close={() => open(undefined)}
        />
      )}
      {rows.length > limit && (
        <button onClick={() => more(limit + 100)}>
          加载更多 · 剩余 {rows.length - limit} 条
        </button>
      )}
    </article>
  );
}
