import { Probe } from "./Probe";
import { ModelEvidence, useEvidence } from "./ModelEvidence";
import { RefreshCw, Search, Cpu } from "lucide-react";
import { api } from "./desktop";
import type { DesktopUI } from "./useDesktop";
export function Models({
  go,
  busy,
  id,
  models,
  load,
  query,
  search,
  route,
  rows,
  current,
  running,
  run,
  picker,
  empty,
}: Pick<
  DesktopUI,
  | "go"
  | "busy"
  | "id"
  | "models"
  | "load"
  | "query"
  | "search"
  | "route"
  | "rows"
  | "current"
  | "running"
  | "run"
> & { picker: React.ReactNode; empty: React.ReactNode }) {
  const { groups, failed } = useEvidence(id);
  return rows.length ? (
    <>
      <article>
        <div className="row">
          {picker}
          <button
            className="primary"
            disabled={!current?.Enabled || busy}
            onClick={() =>
              run(async () => load((await api().Models(id)) ?? []))
            }
          >
            <RefreshCw />
            获取模型
          </button>
        </div>
        <p>
          使用第一把启用的密钥查询模型目录。能力标签来自最近 1,000
          条网关记录，未出现的能力仍待验证。
        </p>
      </article>
      {models && (
        <article>
          <div className="row">
            <Search />
            <input
              placeholder="搜索模型 ID"
              value={query}
              onChange={(e) => search(e.target.value)}
            />
          </div>
          {models
            .filter((m) => m.toLowerCase().includes(query.toLowerCase()))
            .map((m) => (
              <div className="row key" key={m}>
                <Cpu />
                <ModelEvidence
                  model={m}
                  url={current?.URL ?? ""}
                  calls={groups.get(m) ?? []}
                  failed={failed}
                />
                <Probe id={id} model={m} />
                <button
                  disabled={running}
                  onClick={() => {
                    route(m);
                    go(3);
                  }}
                >
                  用于网关
                </button>
              </div>
            ))}
          {!models.length && <p>供应商返回了空列表。</p>}
        </article>
      )}
    </>
  ) : (
    empty
  );
}
