import { useState } from "react";
import { ChevronRight } from "lucide-react";
import { ActivityPanel } from "./ActivityPanel";
import { useRange, useReport, useView } from "./Explore";
import { api } from "./desktop";
import { clientName, fmt, usd, type Query } from "./activity";
import { purposeName } from "./purpose";
import "./styles/purpose.css";

const fields = {
  Client: "客户端",
  Model: "入口模型",
  Project: "项目",
  Provider: "供应商",
  Account: "账号",
};
type Key = keyof typeof fields;

export function PurposeUsage({ names }: { names: Map<number, string> }) {
  const { q, toolbar, stamp } = useRange("purposeRange");
  const [filter, set] = useView<Partial<Record<Key, string>>>(
    "purposeFilter",
    {},
  );
  const [detail, open] = useState<Query>();
  const query = { ...q, ...filter, Outlet: true };
  const { data, notice } = useReport(
    [query, stamp],
    () => api().Activity({ ...query, Limit: 1, WithPurposes: true }),
    q.Until > q.From,
  );
  const entries = Object.entries(data?.Purposes ?? {}).sort(
    ([, a], [, b]) => b.Count - a.Count,
  );
  const unknown = data?.Purposes?.unknown?.Count || 0;
  function label(k: Key, v: string) {
    if (k === "Client") return clientName(v);
    if (k === "Provider")
      return (
        names.get(+v) || (+v === -2 ? "订阅" : +v ? "供应商 #" + v : "未选线路")
      );
    return v;
  }
  return (
    <div className="explore purposeView">
      {toolbar}
      <div className="facets">
        {(Object.keys(fields) as Key[]).map((k) => (
          <select
            key={k}
            aria-label={fields[k]}
            value={filter[k] || ""}
            onChange={(e) => set({ ...filter, [k]: e.target.value })}
          >
            <option value="">{fields[k]}</option>
            {[...new Set([filter[k], ...(data?.Choices?.[k] || [])])].map(
              (v) =>
                v && (
                  <option key={v} value={v}>
                    {label(k, v)}
                  </option>
                ),
            )}
          </select>
        ))}
        <button onClick={() => set({})}>重置</button>
      </div>
      {notice}
      {data && (
        <article>
          <div className="row">
            <h2 className="grow">请求用途</h2>
            <small>
              {fmt(data.Count)} 次请求 · {fmt(data.Attempts)} 次上游尝试
            </small>
          </div>
          {data.Count === 0 ? (
            <p>所选范围暂无本机出口记录。</p>
          ) : (
            <>
              <p>
                用途未知 {fmt(unknown)} 次（
                {((unknown * 100) / data.Count).toFixed(1)}
                %）。仅按客户端标记和压缩接口分类。
              </p>
              <div className="purposeGrid purposeHead">
                <span>用途 / 请求占比</span>
                <span>输入 / 输出</span>
                <span>缓存读取</span>
                <span>计量 / 请求</span>
                <span>预估费用</span>
                <span>失败 / 未确认</span>
              </div>
              {entries.map(([kind, u]) => {
                const t = u.Totals;
                return (
                  <button
                    className="purposeGrid"
                    key={kind}
                    onClick={() =>
                      open({ ...query, Snapshot: data.Snapshot, Purpose: kind })
                    }
                  >
                    <span>
                      {purposeName(kind)}
                      <i>
                        <i
                          style={{ width: (u.Count * 100) / data.Count + "%" }}
                        />
                      </i>
                    </span>
                    <span>
                      {t.Known ? fmt(t.Input) : "—"}
                      <small>{t.Known ? fmt(t.Output) : "—"}</small>
                    </span>
                    <span>
                      {t.ReadReported ? fmt(t.Cached) : "—"}
                      <small>{fmt(t.ReadReported)} 次上报</small>
                    </span>
                    <span>
                      {fmt(t.Known)} / {fmt(u.Count)}
                    </span>
                    <span>
                      {t.Priced ? usd(t.Cost) : "—"}
                      <small>{fmt(t.Priced)} 次计价</small>
                    </span>
                    <span className={u.Failures ? "bad" : ""}>
                      {u.Failures} / {u.Unconfirmed}
                      <small>{u.Canceled} 次取消</small>
                    </span>
                    <ChevronRight />
                  </button>
                );
              })}
              <small>
                缓存已含在输入中。订阅不折算金额，横线表示缺少数据。选择一行查看相关请求。
              </small>
            </>
          )}
        </article>
      )}
      {detail && (
        <ActivityPanel
          title={purposeName(detail.Purpose) + " · 出口请求"}
          query={detail}
          close={() => open(undefined)}
        />
      )}
    </div>
  );
}
