import { useState, useEffect } from "react";
import { api } from "./desktop";
import type { DesktopUI } from "./useDesktop";
import { DirectoryPicker } from "./DirectoryPicker";
export type Group = {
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
  function save(g: Group, remove = false) {
    run(async () => {
      await api().ChangeGroup(g, remove);
      set((await api().Groups()) || []);
      if (!remove) edit(empty);
      await readDirectory();
    });
  }
  return (
    <article>
      <h2>统一网关 · 路由组</h2>
      <p>
        订阅优先于
        API。顺序备用允许跨模型，其余模板要求同名模型。请求可能转发到所选的任一账号，客户端只需选择组名。
      </p>
      {error && <small role="alert">无法读取组配置</small>}
      {groups.map((g) => (
        <div className="row" key={g.Name}>
          <b className="grow">
            group/{g.Name} · {g.IDs.length} 条线路{" "}
            {g.AllowPaid ? "· 允许付费" : ""}
          </b>
          <button onClick={() => edit({ ...g, Name: "", AllowPaid: false })}>
            套用
          </button>
          <button
            disabled={busy}
            onClick={() => {
              if (window.confirm("删除组 " + g.Name + "？")) save(g, true);
            }}
          >
            删除
          </button>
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
          change={(IDs) => edit({ ...draft, IDs, AllowPaid: false })}
        />
        <button
          disabled={busy || draft.IDs.length < 2 || !draft.Name}
          onClick={() => save(draft)}
        >
          创建组
        </button>
      </div>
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
