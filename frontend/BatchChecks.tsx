import { useEffect, useRef, useState } from "react";
import { api, type PublishedModel } from "./desktop";
import { checks } from "./Probe";
import { candidates, compare } from "./comparisonQueue";
export function BatchChecks({ directory }: { directory: PublishedModel[] }) {
  const [model, pick] = useState(""),
    [kind, choose] = useState(checks[0][0]);
  const [selected, set] = useState<string[]>([]),
    [status, show] = useState<Record<string, string>>({});
  const [busy, lock] = useState(false),
    [message, note] = useState("");
  const active = useRef<AbortController | null>(null);
  useEffect(() => () => active.current?.abort(), []);
  const groups = candidates(directory);
  const options = groups.find(([name]) => name === model)?.[1] ?? [];
  const targets = options.filter((m) => selected.includes(m.ID));
  const toggle = (id: string) => {
    set((prev) =>
      prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id],
    );
    note("");
  };
  async function start() {
    if (active.current) return;
    const ctrl = new AbortController();
    active.current = ctrl;
    lock(true);
    show({});
    note("");
    try {
      await compare(
        targets,
        (id) => api().ProbeEntry(id, kind),
        (id, result) => show((old) => ({ ...old, [id]: result })),
        ctrl.signal,
      );
      note(
        ctrl.signal.aborted
          ? "已停止后续请求"
          : "本轮结束，可在健康报告查看历史。",
      );
    } catch (e) {
      note(String(e));
    } finally {
      active.current = null;
      lock(false);
    }
  }
  return (
    <article className="runPanel">
      <h2>同模型对照评测</h2>
      <small>
        使用相同的合成题，逐家直连 Chat 接口。每家选一个账号，最多 4
        家。每次输出上限 128 Token，可能计费，不经过任务预算。
      </small>
      {!groups.length ? (
        <p>暂无可测线路。请先在模型库同步支持 Chat 的 API 模型。</p>
      ) : (
        <>
          <div className="row">
            <select
              className="grow"
              aria-label="对照模型"
              disabled={busy}
              value={model}
              onChange={(e) => {
                pick(e.target.value);
                set([]);
                show({});
                note("");
              }}
            >
              <option value="">选择模型 · 多家供应商优先</option>
              {groups.map(([name, list]) => (
                <option key={name} value={name}>
                  {name} · {new Set(list.map((m) => m.Source.Provider)).size} 家
                </option>
              ))}
            </select>
            <select
              aria-label="评测项目"
              value={kind}
              disabled={busy}
              onChange={(e) => {
                choose(e.target.value);
                show({});
                note("");
              }}
            >
              {checks.map(([name]) => (
                <option key={name}>{name}</option>
              ))}
            </select>
          </div>
          <small>{checks.find(([name]) => name === kind)?.[1]}</small>
          {options.map((m) => (
            <div key={m.ID} className="row">
              <label className="grow">
                <input
                  type="checkbox"
                  checked={selected.includes(m.ID)}
                  disabled={
                    busy ||
                    (!selected.includes(m.ID) &&
                      (targets.length >= 4 ||
                        targets.some(
                          (x) => x.Source.Provider === m.Source.Provider,
                        )))
                  }
                  onChange={() => toggle(m.ID)}
                />
                {m.Source.Label}
              </label>
              <span>{status[m.ID]}</span>
            </div>
          ))}
          <div className="row">
            <small className="grow" role="status">
              {message || "仅发送给已勾选账号，离开页面将停止后续请求。"}
            </small>
            {busy ? (
              <button
                onClick={() => {
                  active.current?.abort();
                  note("正在等待当前请求完成…");
                }}
              >
                停止后续请求
              </button>
            ) : (
              <button
                className="primary"
                disabled={!targets.length}
                onClick={start}
              >
                发送 {targets.length} 次评测请求
              </button>
            )}
          </div>
        </>
      )}
    </article>
  );
}
