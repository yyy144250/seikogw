import { useEffect, useState, useRef, type ReactNode } from "react";
import type { State } from "./desktop";
import type { Call } from "./history";
import { api } from "./desktop";
import type { Activity, Query } from "./activity";
import { ActivityRows, Metrics } from "./ActivityRows";
import { RequestList } from "./RequestList";

export function Panel({
  title,
  close,
  children,
}: {
  title: string;
  close: () => void;
  children: ReactNode;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    const el = ref.current!;
    el.showModal();
    return () => el.close();
  }, []);
  return (
    <dialog
      className="activityPanel"
      ref={ref}
      aria-label={title}
      onCancel={close}
    >
      <div className="row panelHead">
        <h2 className="grow">{title}</h2>
        <button autoFocus onClick={close}>
          关闭
        </button>
      </div>
      {children}
    </dialog>
  );
}

export function ActivityPanel({
  title,
  query,
  providers,
  close,
}: {
  title: string;
  query: Query;
  providers?: State["Providers"];
  close: () => void;
}) {
  const [q, set] = useState(query),
    [page, show] = useState<Activity>(),
    [error, fail] = useState(false);
  const [selected, open] = useState<Call>();
  useEffect(() => {
    let live = true;
    show(undefined);
    fail(false);
    api()
      .Activity({ ...q, Limit: 30 })
      .then((p) => {
        if (live) show(p);
      })
      .catch(() => {
        if (live) fail(true);
      });
    return () => {
      live = false;
    };
  }, [q]);
  const offset = q.Offset ?? 0;
  function move(n: number) {
    set({ ...q, Offset: n, Snapshot: page?.Snapshot });
  }
  return (
    <Panel title={title} close={close}>
      <div className="row">
        {(["", "failure", "success"] as const).map((key, i) => (
          <button
            key={key}
            aria-pressed={(q.Outcome ?? "") === key}
            onClick={() => set({ ...query, Outcome: key })}
          >
            {["全部", "失败", "成功"][i]}
          </button>
        ))}
        <div className="grow" />
        <button onClick={() => set({ ...query, Outcome: q.Outcome })}>
          刷新
        </button>
      </div>
      {error ? (
        <p role="alert">读取记录失败，请重试。</p>
      ) : !page ? (
        <p>读取中…</p>
      ) : (
        <>
          <Metrics page={page} />
          {page.Rows[0] && offset === 0 && (
            <small>
              最近匹配 · {new Date(page.Rows[0].At).toLocaleString()} ·{" "}
              {page.Rows[0].Upstream || page.Rows[0].Model} ·{" "}
              {providers?.find((p) => p.ID === page.Rows[0].Provider)?.Name ||
                (page.Rows[0].Provider === -2
                  ? "ChatGPT 订阅"
                  : page.Rows[0].Provider
                    ? "供应商 #" + page.Rows[0].Provider
                    : "来源未知")}
            </small>
          )}
          {!page.Count ? (
            <p>暂无匹配的网关调用。</p>
          ) : (
            <>
              <ActivityRows rows={page.Rows} open={open} />
              <div className="row">
                <small className="grow">
                  {offset + 1}–{offset + page.Rows.length} / {page.Count}
                </small>
                <button disabled={!offset} onClick={() => move(offset - 30)}>
                  上一页
                </button>
                <button
                  disabled={offset + 30 >= page.Count}
                  onClick={() => move(offset + 30)}
                >
                  下一页
                </button>
              </div>
            </>
          )}
        </>
      )}
      {selected && (
        <Panel title="请求记录" close={() => open(undefined)}>
          <RequestList
            rows={[selected]}
            hasEvents
            search={() => open(undefined)}
          />
        </Panel>
      )}
    </Panel>
  );
}
