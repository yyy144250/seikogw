import { useState, useEffect } from "react";
import { api } from "./desktop";
import type { DesktopUI } from "./useDesktop";
import { DirectoryPicker } from "./DirectoryPicker";
export type Group = {
  Prices?: Record<string, { Input: number; Cache: number; Output: number }>;
  Template: string;
  Name: string;
  IDs: string[];
  AllowPaid: boolean;
};
const empty: Group = { Template: "", Name: "", IDs: [], AllowPaid: false };
export function UnifiedGroups({
  directory,
  run,
  readDirectory,
  busy,
}: DesktopUI) {
  const [pending, ask] = useState("");
  const [groups, set] = useState<Group[]>([]),
    [draft, edit] = useState(empty),
    [error, fail] = useState(false);
  useEffect(() => {
    let live = true;
    api()
      .Groups()
      .then((v) => {
        if (live) set(v || []);
      })
      .catch(() => {
        if (live) fail(true);
      });
    return () => {
      live = false;
    };
  }, []);
  const creationHint = !draft.Name.trim()
    ? "请填写组名，并选择至少两个模型。"
    : draft.IDs.length < 2
      ? "请选择至少两个模型。"
      : !draft.AllowPaid && draft.IDs.some((id) => id.startsWith("api/"))
        ? "选择了 API 线路，请先确认付费授权。"
        : "";
  function save(g: Group, remove = false) {
    run(async () => {
      await api().ChangeGroup(g, remove);
      set((await api().Groups()) || []);
      if (!remove) edit(empty);
      await readDirectory();
    });
  }
  return (
    <article className="routeEditor">
      <h2>统一网关 · 路由组</h2>
      <p>
        订阅优先于
        API。顺序备用允许跨模型，其余模板要求同名模型。请求可能转发到所选的任一账号，客户端只需选择组名。
      </p>
      {error && <small role="alert">无法读取组配置</small>}
      {groups.map((g) => (
        <div className="row" key={g.Name}>
          <details className="grow">
            <summary>
              group/{g.Name} · {g.IDs.length} 条线路{" "}
              {g.AllowPaid ? "· 允许付费" : ""}·{" "}
              {g.Template === "ordered"
                ? "顺序备用"
                : g.Template === "primary"
                  ? "首项加权"
                  : "均匀轮询"}
            </summary>
            {g.IDs.map((id) => (
              <small key={id}>
                {directory.find((m) => m.ID === id && !m.Hidden)?.Source
                  .Label || "不可用"}{" "}
                · {id}
              </small>
            ))}
          </details>
          <button onClick={() => edit({ ...g, Name: "", AllowPaid: false })}>
            套用
          </button>
          <button
            disabled={busy}
            onClick={() => {
              if (pending === g.Name) {
                save(g, true);
                ask("");
              } else ask(g.Name);
            }}
          >
            {pending === g.Name ? "确认删除" : "删除"}
          </button>
          {pending === g.Name && <button onClick={() => ask("")}>取消</button>}
        </div>
      ))}
      <div className="sources">
        {[
          ["", "均匀轮询"],
          ["primary", "首项 3 倍权重"],
          ["ordered", "按顺序备用"],
        ].map(([id, name]) => (
          <button
            key={id}
            aria-pressed={draft.Template === id}
            onClick={() => edit({ ...draft, Template: id })}
          >
            {name}
          </button>
        ))}
      </div>
      <div className="row">
        <input
          className="grow"
          placeholder="新组名，如 coding"
          aria-label="新组名"
          value={draft.Name}
          onChange={(e) => edit({ ...draft, Name: e.target.value })}
        />
        <DirectoryPicker
          multiple
          name="路由组"
          models={directory.filter(
            (m) => !m.Hidden && m.Chat && !m.ID.startsWith("group/"),
          )}
          value={draft.IDs}
          change={(IDs) =>
            edit({ ...draft, IDs, Prices: {}, AllowPaid: false })
          }
        />
        <button
          disabled={busy || !!creationHint}
          aria-describedby={creationHint ? "route-creation-hint" : undefined}
          onClick={() => save(draft)}
        >
          创建组
        </button>
      </div>
      {creationHint && <small id="route-creation-hint">{creationHint}</small>}
      {draft.IDs.filter((id) => id.startsWith("api/")).map((id) => (
        <details key={id}>
          <summary>{id} · 可选单价（美元 / 百万 Token）</summary>
          <div className="row">
            {(["Input", "Cache", "Output"] as const).map((k, i) => (
              <label key={k}>
                {["普通输入", "缓存输入", "输出"][i]}
                <input
                  type="number"
                  min="0"
                  step="any"
                  value={draft.Prices?.[id]?.[k] ?? ""}
                  onChange={(e) =>
                    edit({
                      ...draft,
                      Prices: {
                        ...draft.Prices,
                        [id]: {
                          Input: 0,
                          Cache: 0,
                          Output: 0,
                          ...draft.Prices?.[id],
                          [k]: Number(e.target.value),
                        },
                      },
                    })
                  }
                />
              </label>
            ))}
          </div>
        </details>
      ))}
      {draft.IDs.some((id) => id.startsWith("api/")) && (
        <label>
          <input
            type="checkbox"
            checked={draft.AllowPaid}
            onChange={(e) => edit({ ...draft, AllowPaid: e.target.checked })}
          />
          允许付费 API 调用（订阅耗尽、冷却或请求失败时也可转发）
        </label>
      )}
    </article>
  );
}
