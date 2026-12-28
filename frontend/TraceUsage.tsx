import { useState } from "react";
import { BookOpen, Radio, RefreshCw } from "lucide-react";
import { api } from "./desktop";
import { useReport } from "./Explore";
import { TraceSetup } from "./TraceSetup";
import { TraceResults } from "./TraceResults";
import { statuses, type TraceScope } from "./traceRun";
import { firstPage, type TraceQuery } from "./traceReport";
import "./styles/traceUsage.css";

function Collector({
  revision,
  refresh,
  guide,
}: {
  revision: number;
  refresh: () => void;
  guide: () => void;
}) {
  const [busy, setBusy] = useState(false);
  const [error, fail] = useState("");
  const [check, recheck] = useState(0);
  const { data, notice } = useReport([revision, check], async () => ({
    active: await api().TraceListening(),
  }));
  async function toggle(start: boolean) {
    setBusy(true);
    fail("");
    try {
      await api().TraceListen(start);
    } catch {
      fail(
        start
          ? "无法开启采集。请检查本机 4319 端口是否已由命令行采集器或其他程序占用。"
          : "停止采集失败，请刷新后重试。",
      );
    } finally {
      recheck((n) => n + 1);
      setBusy(false);
    }
  }
  return (
    <div>
      <div className="row traceToolbar">
        <h2>
          <Radio aria-hidden="true" />
          桌面采集
        </h2>
        {notice}
        {data && (
          <>
            <span role="status" className={data.active ? "ok" : undefined}>
              {data.active ? "已开启" : "未开启"}
            </span>
            <span>127.0.0.1:4319</span>
            <button disabled={busy} onClick={() => toggle(!data.active)}>
              {data.active ? "停止采集" : "开启采集"}
            </button>
          </>
        )}
        <div className="row">
          <button onClick={guide}>
            <BookOpen aria-hidden="true" />
            接入与单价
          </button>
          <button
            disabled={busy}
            onClick={() => {
              fail("");
              refresh();
            }}
            title="重读应用列表与当前报告，返回首页"
          >
            <RefreshCw aria-hidden="true" />
            刷新
          </button>
        </div>
      </div>
      {error && (
        <p role="alert" className="error">
          {error}
        </p>
      )}
    </div>
  );
}

function Filters({
  scopes,
  q,
  names,
  change,
}: {
  scopes: TraceScope[];
  q: TraceQuery;
  names: string[];
  change: (next: TraceQuery) => void;
}) {
  const apps = [...new Set(scopes.map((s) => s.app))];
  function apply(fields: Partial<TraceQuery>) {
    change(firstPage({ ...q, ...fields }));
  }
  return (
    <div className="traceFilters">
      <label>
        应用
        <select
          value={q.app}
          onChange={(e) =>
            apply({ ...scopes.find((s) => s.app === e.target.value), name: "" })
          }
        >
          {apps.map((app) => (
            <option key={app}>{app}</option>
          ))}
        </select>
      </label>
      <label>
        环境
        <select
          value={q.environment}
          onChange={(e) => apply({ environment: e.target.value, name: "" })}
        >
          {scopes
            .filter((s) => s.app === q.app)
            .map((s) => (
              <option key={s.environment}>{s.environment}</option>
            ))}
        </select>
      </label>
      <label>
        时间
        <select
          value={q.days}
          onChange={(e) => apply({ days: Number(e.target.value), name: "" })}
        >
          <option value={1}>近 24 小时</option>
          <option value={7}>近 7 天</option>
          <option value={30}>近 30 天</option>
        </select>
      </label>
      <label>
        运行状态
        <select
          value={q.status}
          onChange={(e) => apply({ status: e.target.value })}
        >
          <option value="">全部状态</option>
          {Object.entries(statuses).map(([k, label]) => (
            <option key={k} value={k}>
              {label}
            </option>
          ))}
        </select>
      </label>
      <label>
        操作
        <select
          value={q.name}
          onChange={(e) => apply({ name: e.target.value })}
        >
          <option value="">全部操作</option>
          {q.name && !names.includes(q.name) && (
            <option value={q.name}>{q.name}</option>
          )}
          {names.map((name) => (
            <option key={name} value={name}>
              {name}
            </option>
          ))}
        </select>
      </label>
    </div>
  );
}

export function TraceUsage() {
  const [revision, bump] = useState(0);
  const [setup, guide] = useState(false);
  const [selected, select] = useState<TraceQuery>();
  const catalog = useReport(
    revision,
    async () => (await api().TraceApps()) ?? [],
  );
  const scopes = catalog.data ?? [];
  const q =
    selected &&
    scopes.some(
      (s) => s.app === selected.app && s.environment === selected.environment,
    )
      ? selected
      : { ...scopes[0], days: 7, status: "", name: "", offset: 0 };
  const report = useReport(
    [revision, q],
    () => api().TraceReport(q),
    scopes.length > 0,
  );
  const filtered = !!(q.status || q.name);
  function refresh() {
    select(scopes.length ? firstPage(q) : undefined);
    bump((n) => n + 1);
  }
  return (
    <div className="explore traceUsage">
      <Collector
        revision={revision}
        refresh={refresh}
        guide={() => guide(true)}
      />
      {setup && (
        <TraceSetup
          close={() => guide(false)}
          selected={scopes.length ? q : undefined}
          scopes={scopes}
          registered={(scope) => {
            select({ ...scope, days: 7, status: "", name: "", offset: 0 });
            bump((n) => n + 1);
          }}
        />
      )}
      {catalog.notice}
      {catalog.data && !scopes.length && (
        <article>
          <h2>注册第一个 AI 应用</h2>
          <p>
            用 SDK 记录 Agent
            的一次完整运行，查看每次成功的成本、模型调用和工具耗时。只采集已接入应用上报的运行摘要。
            先开启桌面采集，再注册自己的应用，或用本地示例试跑 4 次代码审查。
          </p>
          <button className="primary" onClick={() => guide(true)}>
            接入第一个应用
          </button>
        </article>
      )}
      {!!scopes.length && (
        <>
          <Filters
            scopes={scopes}
            q={q}
            names={report.data?.names ?? []}
            change={select}
          />
          {report.notice}
          {report.data &&
            (report.data.stats.runs ? (
              <TraceResults report={report.data} q={q} change={select} />
            ) : (
              <article>
                <h2>{filtered ? "没有匹配的运行" : "这段时间没有运行记录"}</h2>
                {filtered ? (
                  <p>试试查看所有状态和操作。</p>
                ) : (
                  <p>可以扩大时间范围，或在应用上报结束后点“刷新”。</p>
                )}
                {filtered ? (
                  <button
                    onClick={() =>
                      select(firstPage({ ...q, status: "", name: "" }))
                    }
                  >
                    清除状态和操作筛选
                  </button>
                ) : (
                  <button onClick={() => guide(true)}>查看接入步骤</button>
                )}
              </article>
            ))}
        </>
      )}
    </div>
  );
}
