import { useState, useContext } from "react";
import { api } from "./desktop";
import { Sample, useView, useReport, type Range } from "./Explore";
import { money, ratio, when, type Usage } from "./usageFacts";
import { clientName, usd, fmt } from "./activity";
import { mean } from "./Drivers";
import { Navigate } from "./Advice";
import { Page } from "./navigation";
type Variant = Usage & {
  Key: string;
  Client: string;
  Launcher: string;
  Stream: string;
  Fallback: string;
  Expected: string;
  Entry: string;
  Target: string;
  Provider: number;
  Source: string;
  Account: string;
  Path: string;
  Protocol: string;
  Inbound: string;
  Effort: string;
  Limit: string;
  ConfiguredWindow?: number;
  Partial: boolean;
  First: number;
  FirstSamples: number;
  MeanFirst: number;
  P50: number;
  P95: number;
  Normal: number;
  Tasks: number;
  Projects: number;
  Samples: string[];
};
export type VariantsReport = {
  Left: string;
  Right: string;
  Options: Variant[] | null;
  Total: number;
  Notes: string[] | null;
};
type Picked = { a: string; b: string };
const blank = { a: "", b: "" };
const prefs = "seikogw:comparison:1";
function saved(): Picked[] {
  try {
    const p = JSON.parse(localStorage.getItem(prefs) || "[]");
    if (Array.isArray(p))
      return p
        .filter(
          (v) =>
            v &&
            [v.a, v.b].every(
              (s) => typeof s === "string" && /^[\da-f]{32}$/.test(s),
            ),
        )
        .slice(0, 8);
  } catch {}
  return [];
}
const word = (v?: string) =>
  v === "unset" ? "未指定" : !v || v === "unknown" ? "未知" : v;
const ms = (n: number) => (n > 0 ? fmt(Math.round(n)) + " ms" : "—");
export function Variants({
  query,
  stamp,
  names,
}: {
  query: Range & { Project: string };
  stamp: number;
  names: Map<number, string>;
}) {
  const [pair, pick] = useView("pair", blank);
  const [history, update] = useState(saved);
  const [message, notify] = useState("");
  const nav = useContext(Navigate);
  const { data: r, notice } = useReport(
    [query, stamp, pair],
    () => api().Variants(query, pair.a, pair.b),
    query.Until > query.From,
  );
  const provider = (v: Variant) =>
    names.get(v.Provider) ||
    (v.Provider === -2
      ? "ChatGPT 订阅"
      : v.Provider
        ? "供应商 #" + v.Provider
        : "未选线路");
  const a = r?.Options?.find((v) => v.Key === r.Left),
    b = r?.Options?.find((v) => v.Key === r.Right);
  const label = (v: Variant) =>
    [
      v.Target || v.Entry,
      provider(v),
      word(v.Effort),
      v.Account,
      v.Launcher?.slice(0, 6),
      v.Key.slice(0, 5),
    ]
      .filter(Boolean)
      .join(" · ");
  const persist = (items: Picked[]) => {
    try {
      localStorage.setItem(prefs, JSON.stringify(items));
      update(items);
      notify("已更新本机方案，仅保存配置组合标识。");
    } catch {
      notify("本机不可存储");
    }
  };
  const facts: Record<string, (v: Variant) => string> = {
    传输方式: (v) => word(v.Stream),
    回退证据: (v) => v.Fallback || "未观察到",
    客户端: (v) => clientName(v.Client),
    启动器版本: (v) => v.Launcher?.slice(0, 10),
    预期选择: (v) => word(v.Expected),
    "入口模型 / 组": (v) => word(v.Entry),
    出站模型: (v) => word(v.Target),
    "来源 / 账号": (v) => provider(v) + " · " + word(v.Account),
    "入口 → 出站档位": (v) => word(v.Inbound) + " → " + word(v.Effort),
    协议: (v) => word(v.Path) + " → " + word(v.Protocol),
    配置上下文窗口: (v) =>
      v.ConfiguredWindow ? fmt(v.ConfiguredWindow) : "未记录",
    入口输出限制: (v) => word(v.Limit),
    观察区间: (v) => when(v.First) + " – " + when(v.Last),
    "请求 / 计量": (v) =>
      v.Requests + " / " + v.Known + " · " + ratio(v.Known, v.Requests),
    "项目 / 任务": (v) => v.Projects + " / " + v.Tasks,
    "平均输入 / 输出": (v) =>
      mean(v.Input, v.Known) + " / " + mean(v.Output, v.Known),
    "平均推理 Token": (v) => mean(v.Reasoning, v.ReasoningKnown),
    平均首段: (v) => ms(v.MeanFirst) + " · " + v.FirstSamples + " 条",
    "首段 P50 / P95": (v) => ms(v.P50) + " / " + ms(v.P95),
    正常停止: (v) => ratio(v.Normal, v.Requests - v.Canceled),
    输出截断: (v) => ratio(v.Truncated, v.Requests - v.Canceled),
    "失败（含截断）": (v) => ratio(v.FailedCalls, v.Requests - v.Canceled),
    "协议回退 / 取消": (v) => v.Fallbacks + " / " + v.Canceled,
    "计价费用 / 次数": (v) => money(v) + " / " + v.Priced,
    单次已计价均值: (v) => (v.Priced ? usd(v.Cost / v.Priced) : "—"),
  };
  return (
    <>
      <div className="row">
        <button onClick={() => pick(blank)}>最近两种配置</button>
        {history.length > 0 && (
          <select
            aria-label="已保存方案"
            value=""
            onChange={(e) => {
              if (e.target.value) pick(history[+e.target.value]);
            }}
          >
            <option value="">本地方案</option>
            {history.map((h, i) => (
              <option key={i} value={i}>
                {[h.a, h.b]
                  .map(
                    (key) =>
                      r?.Options?.find((v) => v.Key === key)?.Target ||
                      key.slice(0, 6),
                  )
                  .join(" / ")}{" "}
                · {i + 1}
              </option>
            ))}
          </select>
        )}
        {history.length > 0 && (
          <button
            className="bare"
            onClick={() =>
              persist(
                history.filter((h) => h.a !== r?.Left || h.b !== r?.Right),
              )
            }
            disabled={!history.some((h) => h.a === r?.Left && h.b === r?.Right)}
          >
            移除此方案
          </button>
        )}
        <div className="grow" />
        <button
          disabled={!a || !b || a === b}
          onClick={() => {
            if (a && b)
              persist(
                [
                  { a: a.Key, b: b.Key },
                  ...history.filter((h) => h.a !== a.Key || h.b !== b.Key),
                ].slice(0, 8),
              );
          }}
        >
          保存组合
        </button>
      </div>
      {message && <small role="status">{message}</small>}
      {notice}
      {r && (
        <>
          <small>
            按观察到的条件分组 · 共 {r.Total} 组，列出最近 200
            组。默认优先展示同一客户端最近的两种配置，时间先后不能证明主动切换。
          </small>
          <div className="splitGrid">
            {([a, b] as const).map((v, i) => (
              <article key={i}>
                <h2>
                  {i ? "B" : "A"} · {v ? fmt(v.Requests) + " 次" : "未选择"}
                </h2>
                <select
                  aria-label={"配置" + (i ? "B" : "A")}
                  style={{ width: "100%", marginTop: 12 }}
                  value={v?.Key || ""}
                  onChange={(e) =>
                    pick(
                      i
                        ? { a: r.Left, b: e.target.value }
                        : { a: e.target.value, b: r.Right },
                    )
                  }
                >
                  <option disabled value="">
                    选择另一组配置
                  </option>
                  {r.Options?.map((o) => (
                    <option key={o.Key} value={o.Key}>
                      {label(o)}
                    </option>
                  ))}
                </select>
                {v && (
                  <>
                    <div className="ledger">
                      <span>
                        首段 P95 <b>{ms(v.P95)}</b> · {v.FirstSamples} 条
                      </span>
                      <span>
                        输出截断 <b>{v.Truncated} 次</b>
                      </span>
                      <span>
                        已计价 <b>{money(v)}</b> · {v.Priced}/{v.Requests}
                      </span>
                    </div>
                    <div className="row" style={{ marginTop: 12 }}>
                      <small>样本</small>
                      {v.Samples.map((id) => (
                        <Sample key={id} id={id} />
                      ))}
                    </div>
                  </>
                )}
              </article>
            ))}
          </div>
          <div className="evidence">
            <b>自然使用记录 · 无法推断模型能力或因果关系</b>
            {r.Notes?.map((n) => (
              <small key={n}>{n}</small>
            ))}
            <small>
              窗口仅表示启动器的显式设置。正常停止仅计有明确生成证据的请求，停止、截断及失败均以未取消请求为分母。首段耗时仅含已测样本。
            </small>
            <div className="row">
              <button onClick={() => nav?.(Page.bench)}>
                打开受控工程评测
              </button>
            </div>
          </div>
          {a && b && (
            <article>
              <div className="pair">
                <small>观察条件</small>
                <b>A · {a.Target}</b>
                <b>B · {b.Target}</b>
              </div>
              {Object.entries(facts).map(([name, read]) => (
                <div
                  key={name}
                  className={"pair" + (read(a) !== read(b) ? " changed" : "")}
                >
                  <small>{name}</small>
                  <span>{read(a) || "未知"}</span>
                  <span>{read(b) || "未知"}</span>
                </div>
              ))}
            </article>
          )}
        </>
      )}
    </>
  );
}
