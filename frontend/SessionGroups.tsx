import { useState } from "react";
import { ChevronRight } from "lucide-react";
import { fmt, usd, outcome, type Activity } from "./activity";
import { api } from "./desktop";
import { useReport } from "./Explore";
import { Panel } from "./Panel";
import { RequestDetail } from "./RequestDetail";
import type { Call } from "./history";
import { purposeName } from "./purpose";
import "./styles/sessionGroups.css";

type Dimension = "purpose" | "model" | "result";
type Scope = { session: string; snapshot: number };
type Totals = Activity["Totals"];
export type SessionMatch = {
  Dimension: Dimension;
  Key: string;
  Exclude?: string[];
};
export type SessionGroup = {
  Key: string;
  Other: boolean;
  Exclude?: string[];
  Totals: Totals;
  Share: number | null;
};
const results = new Map([
  ["success", "成功"],
  ["failure", "失败或受限"],
  ["unknown", "未确认"],
  ["canceled", "取消"],
]);
function groupName(g: SessionGroup, dim: Dimension) {
  if (g.Other) return "其他（合计）";
  if (dim === "purpose") return purposeName(g.Key);
  if (dim === "result") return results.get(g.Key) || "未确认";
  return g.Key || "出站目标未知";
}

export function SessionGroups({
  session,
  snapshot,
  groups,
  totals,
}: Scope & {
  groups: Record<string, SessionGroup[]>;
  totals: Totals;
}) {
  const [dim, dimension] = useState<Dimension>("purpose");
  const [metric, rank] = useState("tokens");
  const [selected, open] = useState<SessionGroup>();
  const cost = metric === "cost";
  return (
    <div className="sessionGroups">
      <div className="row">
        <b className="grow">主要消耗</b>
        <select
          aria-label="消耗分组"
          value={dim}
          onChange={(e) => dimension(e.target.value as Dimension)}
        >
          <option value="purpose">按用途</option>
          <option value="model">按出站模型</option>
          <option value="result">按结果</option>
        </select>
        <select
          aria-label="消耗排序"
          value={metric}
          onChange={(e) => rank(e.target.value)}
        >
          <option value="tokens">Token 从高到低</option>
          <option value="cost" disabled={!totals.Priced}>
            费用从高到低
          </option>
        </select>
      </div>
      <small>
        {cost ? "占已计价小计，订阅不折算金额" : "占已报告 Token，含订阅"} ·
        切换分组仅改变查看角度，点击查看请求。
      </small>
      {groups[dim + ":" + metric].map((g) => {
        const t = g.Totals;
        const label = groupName(g, dim);
        return (
          <button
            type="button"
            key={JSON.stringify([g.Other, g.Key])}
            onClick={(e) => {
              e.currentTarget.focus({ preventScroll: true });
              open(g);
            }}
            title={label + " · 查看请求"}
          >
            <span>
              <b>{label}</b>
              <small>
                {fmt(t.Requests)} 次请求
                {t.Subscription
                  ? " · 其中订阅 " + fmt(t.Subscription) + " 次"
                  : ""}
              </small>
            </span>
            <span>
              <b>{t.Known ? fmt(t.Input + t.Output) + " tok" : "计量未知"}</b>
              <small>
                {t.Known}/{t.Requests} 有计量
              </small>
            </span>
            <span>
              <b>
                {t.Priced
                  ? usd(t.Cost)
                  : t.Subscription === t.Requests
                    ? "仅订阅"
                    : "未计价"}
              </b>
              <small>
                {t.Priced}/{t.Requests} 已计价
              </small>
            </span>
            <b>
              {g.Share == null || !(cost ? t.Priced : t.Known)
                ? "—"
                : (g.Share * 100).toFixed(1) + "%"}
            </b>
            <ChevronRight aria-hidden="true" />
          </button>
        );
      })}
      {selected && (
        <GroupRequests
          session={session}
          snapshot={snapshot}
          dim={dim}
          group={selected}
          close={() => open(undefined)}
        />
      )}
    </div>
  );
}

function GroupRequests({
  session,
  snapshot,
  dim,
  group,
  close,
}: Scope & {
  dim: Dimension;
  group: SessionGroup;
  close: () => void;
}) {
  const [offset, page] = useState(0);
  const [row, open] = useState<Call>();
  const query = {
    Session: session,
    Snapshot: snapshot,
    SessionGroup: { Dimension: dim, Key: group.Key, Exclude: group.Exclude },
    Offset: offset,
    Limit: 30,
  };
  const { data, notice } = useReport(query, () => api().Activity(query));
  return (
    <Panel
      title={
        groupName(group, dim) + " · " + fmt(group.Totals.Requests) + " 次请求"
      }
      scrollKey={offset}
      close={close}
    >
      <div className="sessionGroups">
        {notice}
        {data && !data.Count && <p>记录不可用，请关闭面板刷新会话。</p>}
        {data?.Rows.map((r) => {
          const sub = r.Provider === -2 || r.SourceKind === "subscription";
          return (
            <button
              type="button"
              key={r.ID}
              onClick={(e) => {
                e.currentTarget.focus({ preventScroll: true });
                open(r);
              }}
            >
              <span>
                <b>{r.Upstream || "出站目标未知"}</b>
                <small>{new Date(r.At).toLocaleString()}</small>
              </span>
              <span>
                <b>{r.Known ? fmt(r.Input + r.Output) + " tok" : "计量未知"}</b>
                <small>{purposeName(r.Purpose)}</small>
              </span>
              <span>
                {sub ? "订阅" : r.Priced && r.Known ? usd(r.Cost) : "未计价"}
              </span>
              <span>{outcome(r)}</span>
              <ChevronRight aria-hidden="true" />
            </button>
          );
        })}
        {data && data.Count > 30 && (
          <div className="row sessionPager">
            <button disabled={!offset} onClick={() => page(offset - 30)}>
              较新
            </button>
            <span>
              {1 + offset / 30} / {Math.ceil(data.Count / 30)}
            </span>
            <button
              disabled={offset + 30 >= data.Count}
              onClick={() => page(offset + 30)}
            >
              较早
            </button>
          </div>
        )}
        {row && <RequestDetail row={row} close={() => open(undefined)} />}
      </div>
    </Panel>
  );
}
