import { RefreshCw } from "lucide-react";
import { useEffect, useState } from "react";
import type { State } from "./desktop";
import type { Call } from "./history";
import { api } from "./desktop";
import type { Activity, Query } from "./activity";
import { ActivityRows, Metrics } from "./ActivityRows";
import { clientName, fmt, usd, outcomeFilter } from "./activity";
import { Panel } from "./Panel";
import { RequestDetail } from "./RequestDetail";

type Entry = {
  Client: string;
  Model: string;
  Started: number;
  Closed?: number;
  Used: number;
};
export function TaskReview({
  task,
  entry,
  providers,
}: {
  task: Call["Task"];
  entry?: Entry;
  providers?: State["Providers"];
}) {
  const [visible, set] = useState(false);
  if (!task?.ID) return null;
  return (
    <>
      <button onClick={() => set(true)}>任务复盘</button>
      {visible && (
        <ActivityPanel
          title={task.Name + " · " + task.ID.slice(0, 8)}
          query={{ Task: task.ID }}
          entry={entry}
          providers={providers}
          close={() => set(false)}
        />
      )}
    </>
  );
}

function TaskStats({
  page,
  query,
  open,
}: {
  page: Activity;
  query: Query;
  open: (c: Call) => void;
}) {
  const [failed, fail] = useState(false);
  const t = page.Totals,
    row = page.Rows[0];
  const sessions = new Set(page.Rows.map((r) => r.Session).filter(Boolean));
  async function highest() {
    try {
      const result = await api().Activity({
        Task: query.Task,
        Snapshot: page.Snapshot,
        ID: page.HighestID,
      });
      if (!result.Rows[0]) throw Error();
      open(result.Rows[0]);
    } catch {
      fail(true);
    }
  }
  return (
    <div className="requestStory">
      <small>
        当前筛选 · 成功 {page.Successful} · 失败 {page.Failures} · 上游尝试{" "}
        {page.Attempts} · 协议回退 {page.Fallbacks} · 其他重试{" "}
        {page.OtherRetries}
        {!!page.Unclassified && " · 未分类追加尝试 " + page.Unclassified}
      </small>
      <div className="row">
        <small className="grow">
          {t.Known
            ? "已报告输入 " + fmt(t.Input) + " · 输出 " + fmt(t.Output)
            : "暂无本机 Token 计量"}{" "}
          · 本页可关联 {sessions.size} 个会话
        </small>
        {page.HighestID && (
          <button onClick={highest}>
            最高已计价请求 · {usd(page.HighestCost)}
          </button>
        )}
        {failed && <small role="alert">记录不可用，请刷新。</small>}
      </div>
      {row?.Project && (
        <small>
          关联项目 · {row.Project} · {row.Revision}
        </small>
      )}
    </div>
  );
}

export function ActivityPanel({
  title,
  entry,
  query,
  providers,
  close,
}: {
  title: string;
  entry?: Entry;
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
  const filter = (value: Query["Outcome"]) =>
    set(outcomeFilter(q, value, page?.Snapshot));
  function move(n: number) {
    set({ ...q, Offset: n, Snapshot: page?.Snapshot });
  }
  return (
    <Panel
      title={title}
      close={close}
      scrollKey={q}
      toolbar={
        <div className="row panelTools">
          <div className="resultFilter" role="group" aria-label="请求结果">
            {(["", "failure", "success", "unknown", "canceled"] as const).map(
              (key, i) => (
                <button
                  key={key}
                  aria-pressed={(q.Outcome ?? "") === key}
                  disabled={!page && !error}
                  onClick={() => filter(key)}
                >
                  {["全部", "失败", "成功", "未确认", "取消"][i]}
                </button>
              ),
            )}
          </div>
          {query.Snapshot ? (
            <small>固定快照 · 关闭后在原页刷新</small>
          ) : (
            <button
              className="bare"
              onClick={() => set({ ...query, Outcome: q.Outcome })}
            >
              <RefreshCw />
              刷新
            </button>
          )}
        </div>
      }
    >
      {entry && (
        <div className="requestStory">
          <b>
            {clientName(entry.Client)} · {entry.Model}
          </b>
          <small>
            入口 · {new Date(entry.Started).toLocaleString()} 至{" "}
            {entry.Closed
              ? new Date(entry.Closed).toLocaleString()
              : "尚未关闭"}{" "}
            · 已受理 {entry.Used} 次
          </small>
        </div>
      )}
      {query.Task && (
        <small>
          按任务 ID 汇总{query.From || query.Until ? "所选日期内" : "全部"}
          已落库记录。受理后可能延迟写入，请刷新核对。请求结果不代表代码验收结果。
        </small>
      )}
      {error ? (
        <div className="row" role="alert">
          <span>读取记录失败</span>
          <button onClick={() => set({ ...q })}>重试</button>
        </div>
      ) : !page ? (
        <p role="status">正在读取记录…</p>
      ) : (
        <>
          {!!page.Count && (
            <details className="requestTotals">
              <summary>
                <strong>{fmt(page.Count)} 条记录</strong>
                <span>
                  {page.Totals.Known
                    ? fmt(page.Totals.Input + page.Totals.Output) + " Token"
                    : "用量未上报"}
                  {!!page.Totals.Known &&
                    page.Totals.Known !== page.Totals.Requests &&
                    "（部分）"}
                </span>
                <span>
                  {page.Totals.Priced
                    ? usd(page.Totals.Cost) +
                      " · " +
                      page.Totals.Priced +
                      " 条计价"
                    : "暂无计价"}
                </span>
                <span>计量明细</span>
              </summary>
              <Metrics page={page} />
            </details>
          )}
          {query.Task && <TaskStats page={page} query={q} open={open} />}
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
            <div className="row">
              <p>
                {q.Outcome
                  ? "当前范围没有这类请求。"
                  : "当前范围暂无网关调用。"}
              </p>
              {q.Outcome && (
                <button onClick={() => filter("")}>查看全部结果</button>
              )}
            </div>
          ) : (
            <>
              <ActivityRows
                sessions={!!query.Task}
                rows={page.Rows}
                open={open}
              />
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
        <RequestDetail
          row={selected}
          provider={providers?.find((p) => p.ID === selected.Provider)?.Name}
          close={() => open(undefined)}
        />
      )}
    </Panel>
  );
}
