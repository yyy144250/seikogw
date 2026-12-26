import { useEffect, useState } from "react";
import { ChevronRight, RefreshCw, Search } from "lucide-react";
import { api } from "./desktop";
import { clientName, fmt, usd } from "./activity";
import { selectView, useReport, useView, useProjectUpdates } from "./Explore";
import { Panel } from "./Panel";
import { RequestDetail } from "./RequestDetail";
import { SessionReview } from "./SessionReview";
import { useSessionSelection } from "./SessionPicker";
import { SessionTimeline } from "./SessionTimeline";
import type { Call } from "./history";
import { WithinSession } from "./SessionLink";
import {
  sessionDuration,
  sessionTitle,
  type SessionSummary,
  type SessionQuery,
} from "./sessionCenter";
import "./styles/sessions.css";

type SessionDrill = SessionQuery & { openGrowth?: boolean };

export default function Sessions() {
  const [q, set] = useView<SessionQuery>("session-filter", {});
  const [request, jump] = useView<SessionDrill | null>("session-request", null);
  const { openGrowth, ...query } = request ?? {};
  // 自动展开只对本次跳转生效。查询及返回页面时保留的仍是原会话条件。
  useEffect(() => {
    if (openGrowth) selectView("session-request", query);
  }, [request]);
  const [stamp, refresh] = useState(0);
  const [active, pick] = useState("");
  const [last, mark] = useView("session-last", "");
  const list = useReport([q, stamp], () => api().Sessions(q));
  const sessions = useSessionSelection(list.data?.Snapshot);
  const reload = () => {
    if (openGrowth) jump(query);
    sessions.clear();
    refresh((n) => n + 1);
  };
  useProjectUpdates(reload);
  const focus = useReport(
    [query, stamp],
    () => api().Sessions(query),
    !!request,
  );
  const clear = () => {
    jump(null);
    pick("");
  };
  const item = request
    ? focus.data?.Rows[0]
    : list.data?.Rows.find((r) => r.Key === active);
  const snapshot = request ? focus.data?.Snapshot : list.data?.Snapshot;
  const offset = q.Offset || 0;
  return (
    <div className="explore sessions">
      <SessionFilters
        key={JSON.stringify(q)}
        q={q}
        set={(next) => {
          sessions.clear();
          set(next);
        }}
      />
      <div className="row sessionListTools">
        {sessions.controls ?? (
          <small className="grow">
            本机出口 ·{" "}
            {list.data
              ? list.data.Total + " 个可关联会话"
              : "仅计有会话依据的请求"}{" "}
            · 筛选后保留整个会话的用量 · 勾选可一起分析
          </small>
        )}
        <button
          className="bare"
          onClick={() => {
            set({ ...q, Offset: 0, Snapshot: 0 });
            reload();
          }}
        >
          <RefreshCw />
          刷新
        </button>
      </div>
      {list.notice}
      {list.data && (
        <article className="sessionList">
          {!list.data.Rows.length && (
            <p>没有匹配的会话。无可靠标识的调用仍保留在用量分析中。</p>
          )}
          {list.data.Rows.map((r, i, rows) => {
            const day = new Date(r.Latest).toLocaleDateString();
            return (
              <div key={r.Key}>
                {(!i ||
                  new Date(rows[i - 1].Latest).toLocaleDateString() !==
                    day) && <h2>{day}</h2>}
                {sessions.row(
                  r,
                  <button
                    className="sessionRow"
                    aria-pressed={r.Key === last}
                    onClick={(e) => {
                      e.currentTarget.focus({ preventScroll: true });
                      pick(r.Key);
                      mark(r.Key);
                    }}
                  >
                    <span>
                      <b title={sessionTitle(r)}>{sessionTitle(r)}</b>
                      <small>
                        {clientName(r.Client)} · {r.Project || "项目未关联"}
                      </small>
                    </span>
                    <span>
                      <b title={r.Model}>{r.Model}</b>
                      <small>
                        {r.Count} 次请求 · {r.Attempts} 次尝试
                      </small>
                    </span>
                    <span>
                      <b>{r.Known ? fmt(r.Tokens) + " tok" : "用量未知"}</b>
                      <small>
                        {r.Priced
                          ? usd(r.Cost) + " · " + r.Priced + " 条计价"
                          : "未计价"}
                      </small>
                    </span>
                    <span>
                      <b className={r.Failed ? "sessionBad" : ""}>
                        {r.Failed
                          ? r.Failed + " 次失败"
                          : r.Uncertain
                            ? r.Uncertain + " 次未确认"
                            : "无失败记录"}
                      </b>
                      <small>{sessionDuration(r.Start, r.End)}</small>
                    </span>
                    <ChevronRight />
                  </button>,
                )}
              </div>
            );
          })}
          {(offset > 0 || list.data.Total > 30) && (
            <div className="row sessionPager">
              <button
                disabled={!offset}
                onClick={() => set({ ...q, Offset: offset - 30 })}
              >
                上一页
              </button>
              <span>
                {offset / 30 + 1} / {Math.ceil(list.data.Total / 30) || 1}
              </span>
              <button
                disabled={offset + 30 >= list.data.Total}
                onClick={() =>
                  set({
                    ...q,
                    Snapshot: list.data!.Snapshot,
                    Offset: offset + 30,
                  })
                }
              >
                下一页
              </button>
            </div>
          )}
        </article>
      )}
      {sessions.panel}
      {item && snapshot ? (
        <SessionDetail
          item={item}
          openGrowth={openGrowth}
          snapshot={snapshot}
          close={clear}
          reload={reload}
        />
      ) : (
        request && (
          <Panel title="关联会话" close={clear}>
            {focus.notice || <p>这条请求缺少可核实的会话依据，无法归组。</p>}
          </Panel>
        )
      )}
    </div>
  );
}
function SessionFilters({
  q,
  set,
}: {
  q: SessionQuery;
  set: (q: SessionQuery) => void;
}) {
  const [draft, change] = useState(q);
  return (
    <form
      className="sessionFilters"
      onSubmit={(e) => {
        e.preventDefault();
        set({ ...draft, Offset: 0, Snapshot: 0 });
      }}
    >
      <input
        type="search"
        aria-label="搜索会话名称或摘要"
        placeholder="名称或会话摘要"
        maxLength={80}
        value={draft.Search || ""}
        onChange={(e) => change({ ...draft, Search: e.target.value })}
      />
      <select
        aria-label="客户端"
        value={draft.Client || ""}
        onChange={(e) => change({ ...draft, Client: e.target.value })}
      >
        <option value="">全部客户端</option>
        {[
          "codex-login",
          "codex-app",
          "codex",
          "workbuddy",
          "codebuddy",
          "claude",
        ].map((c) => (
          <option key={c} value={c}>
            {clientName(c)}
          </option>
        ))}
      </select>
      <input
        aria-label="模型"
        placeholder="模型"
        value={draft.Model || ""}
        onChange={(e) => change({ ...draft, Model: e.target.value })}
      />
      <input
        aria-label="项目"
        placeholder="项目"
        value={draft.Project || ""}
        onChange={(e) => change({ ...draft, Project: e.target.value })}
      />
      <button
        type="button"
        aria-pressed={!!draft.Issues}
        onClick={() => change({ ...draft, Issues: !draft.Issues })}
      >
        失败或未确认
      </button>
      <button className="primary">
        <Search />
        查找
      </button>
      <button
        type="button"
        className="bare"
        onClick={() => {
          change({});
          set({});
        }}
      >
        重置
      </button>
    </form>
  );
}
function SessionDetail({
  item,
  openGrowth,
  snapshot,
  close,
  reload,
}: {
  item: SessionSummary;
  openGrowth?: boolean;
  snapshot: number;
  close: () => void;
  reload: () => void;
}) {
  const [offset, page] = useState(0);
  const [row, open] = useState<Call>();
  const [error, fail] = useState("");
  const [busy, work] = useState(false);
  const calls = useReport([item.Key, snapshot, offset], () =>
    api().SessionCalls(item.Key, snapshot, offset),
  );
  return (
    <WithinSession.Provider value={true}>
      <Panel title={sessionTitle(item)} close={close} scrollKey={offset}>
        <div className="explore">
          <details className="sessionIdentity">
            <summary>
              {clientName(item.Client)} · 本机出口 · 编辑会话名称
            </summary>
            <small>本机会话标识 {item.Key}</small>
            <form
              className="row sessionName"
              onSubmit={async (e) => {
                e.preventDefault();
                const name = new FormData(e.currentTarget).get(
                  "name",
                ) as string;
                work(true);
                try {
                  await api().RenameSession(item.Key, name);
                  close();
                  reload();
                } catch {
                  fail("请使用 80 字以内的名称，不能包含路径分隔符。");
                } finally {
                  work(false);
                }
              }}
            >
              <input
                className="grow"
                aria-label="本机会话名称"
                name="name"
                placeholder="本机会话名称 · 留空恢复默认"
                maxLength={80}
                defaultValue={item.Name}
              />
              <button disabled={busy}>保存名称</button>
            </form>
            {error && <small role="alert">{error}</small>}
          </details>
          <SessionReview
            item={item}
            snapshot={snapshot}
            close={close}
            openGrowth={openGrowth}
          />
          {calls.notice}
          {calls.data && <SessionTimeline rows={calls.data} open={open} />}
          {item.Count > 30 && (
            <div className="row sessionPager">
              <button disabled={!offset} onClick={() => page(offset - 30)}>
                较新
              </button>
              <span>
                {1 + offset / 30} / {Math.ceil(item.Count / 30)}
              </span>
              <button
                disabled={offset + 30 >= item.Count}
                onClick={() => page(offset + 30)}
              >
                较早
              </button>
            </div>
          )}
          {row && <RequestDetail row={row} close={() => open(undefined)} />}
        </div>
      </Panel>
    </WithinSession.Provider>
  );
}
