import { useContext, useEffect, useState } from "react";
import {
  ChevronRight,
  RefreshCw,
  Search,
  SlidersHorizontal,
  X,
} from "lucide-react";
import { Navigate } from "./Advice";
import { Page, requestView } from "./navigation";
import { api } from "./desktop";
import { clientName, fmt, usd } from "./activity";
import { activateViews, selectView, useReport, useView, useProjectUpdates } from "./Explore";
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
import { MAX_SESSIONS } from "./sessionSelection";
import {
  sessionFacts,
  sessionSearch,
  activeSessionFields,
  sessionFields,
} from "./sessionList";
import "./styles/sessions.css";

type SessionDrill = SessionQuery & { openGrowth?: boolean };

export default function Sessions() {
  const nav = useContext(Navigate);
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
  const filtered = Object.keys(sessionSearch(q)).length > 0;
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
          <div className="row grow sessionListInfo">
            <b>
              本机出口{list.data && " · " + fmt(list.data.Total) + " 个会话"}
            </b>
            {filtered && !!list.data?.Rows.length && (
              <small>显示整段会话用量</small>
            )}
            {!!list.data?.Rows.length && (
              <small>勾选后可一起分析，最多 {MAX_SESSIONS} 个</small>
            )}
          </div>
        )}
        <button
          className="bare"
          title={sessions.controls ? "刷新会清空已选会话" : undefined}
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
            <div className="sessionEmpty" role="status">
              <b>
                {offset
                  ? "这一页已没有记录"
                  : filtered
                    ? "没有符合筛选条件的会话"
                    : "暂无可关联的会话"}
              </b>
              {filtered || offset ? (
                <button
                  onClick={() => {
                    sessions.clear();
                    set(offset ? sessionSearch(q) : {});
                  }}
                >
                  {offset ? "返回第一页" : "清除筛选"}
                </button>
              ) : (
                <>
                  <small>没有会话标识的请求，可在用量分析中逐条查看。</small>
                  {nav && (
                    <button onClick={() => {
                      activateViews(requestView);
                      nav(Page.usage);
                    }}>
                      查看请求记录
                    </button>
                  )}
                </>
              )}
            </div>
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
                  <SessionRow
                    row={r}
                    last={r.Key === last}
                    open={() => {
                      pick(r.Key);
                      mark(r.Key);
                    }}
                  />,
                )}
              </div>
            );
          })}
          {!!list.data.Rows.length && (offset > 0 || list.data.Total > 30) && (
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

const latestTime = new Intl.DateTimeFormat("zh-CN", {
  hour: "2-digit",
  minute: "2-digit",
  hour12: false,
});

function SessionRow({
  row: r,
  last,
  open,
}: {
  row: SessionSummary;
  last: boolean;
  open: () => void;
}) {
  const facts = sessionFacts(r);
  const where = clientName(r.Client) + " · " + (r.Project || "项目未关联");
  return (
    <button
      className="sessionRow"
      aria-pressed={last}
      onClick={(e) => {
        e.currentTarget.focus({ preventScroll: true });
        open();
      }}
    >
      <time title={"最近调用 " + new Date(r.Latest).toLocaleString()}>
        {latestTime.format(r.Latest)}
      </time>
      <b className="sessionSubject" title={sessionTitle(r)}>
        {sessionTitle(r)}
      </b>
      <small className="sessionSource" title={where}>
        {where}
      </small>
      <b className="sessionModel" title={r.Model}>
        {r.Model || "模型未知"}
      </b>
      <small className="sessionCalls">
        {fmt(r.Count)} 次请求 · {fmt(r.Attempts)} 次尝试
      </small>
      <b
        className={
          "sessionOutcome" +
          (r.Failed ? " sessionBad" : r.Uncertain ? "" : " sessionQuiet")
        }
      >
        {facts.issues || "无失败记录"}
      </b>
      <small className="sessionLength">{sessionDuration(r.Start, r.End)}</small>
      <b
        className={
          facts.coverage ? "sessionPrice" : "sessionPrice sessionQuiet"
        }
        title={facts.coverage ? "已计价部分估算" : undefined}
      >
        {facts.coverage ? usd(r.Cost) : "未计价"}
      </b>
      <small className="sessionCoverage">{facts.coverage}</small>
      <small className="sessionTokens" title={`${r.Known}/${r.Count} 次已上报`}>
        {facts.tokens}
      </small>
      <ChevronRight />
    </button>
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
  const [expanded, toggle] = useState(false);
  const active = activeSessionFields(q);
  const apply = (next: SessionQuery) => {
    toggle(false);
    const query = sessionSearch(next);
    change(query);
    set(query);
  };
  return (
    <form
      className="sessionFilters"
      onSubmit={(e) => {
        e.preventDefault();
        apply(draft);
      }}
    >
      <input
        type="search"
        aria-label="搜索会话名称或摘要"
        placeholder="搜索会话名称或摘要"
        maxLength={80}
        value={draft.Search || ""}
        onChange={(e) => change({ ...draft, Search: e.target.value })}
      />
      <button className="primary">
        <Search />
        查找
      </button>
      <button
        type="button"
        aria-pressed={!!q.Issues}
        onClick={() => apply({ ...draft, Issues: !q.Issues })}
      >
        失败或未确认
      </button>
      <button
        type="button"
        aria-expanded={expanded}
        title={expanded ? "收起并放弃未应用的筛选" : "按客户端、模型或项目筛选"}
        onClick={() => {
          if (expanded) change({ ...q, Search: draft.Search });
          toggle(!expanded);
        }}
      >
        <SlidersHorizontal />
        筛选{active.length > 0 && " · " + active.length}
      </button>
      {(draft.Search ||
        q.Search ||
        q.Issues ||
        active.length > 0 ||
        expanded) && (
        <button type="button" className="bare" onClick={() => apply({})}>
          重置
        </button>
      )}
      {expanded ? (
        <div className="sessionFields">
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
          <button type="submit">应用筛选</button>
        </div>
      ) : (
        active.length > 0 && (
          <div className="sessionApplied">
            {active.map((key) => (
              <button
                type="button"
                key={key}
                onClick={() => apply({ ...draft, [key]: "" })}
                aria-label={`移除${sessionFields[key]}筛选 ${q[key]}`}
              >
                {sessionFields[key]} ·{" "}
                {key === "Client" ? clientName(q[key]) : q[key]} <X />
              </button>
            ))}
          </div>
        )
      )}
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
