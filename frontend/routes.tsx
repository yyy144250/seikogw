import { useState } from "react";
export type Rule = {
  Input: number;
  Cache: number;
  Output: number;
  ID: number;
  Provider: number;
  Alias: string;
  Model: string;
  Priority: number;
  Weight: number;
};
export function Routes({
  providers,
  rules,
  running,
  model,
  id,
  port,
  run,
}: {
  providers: { ID: number; Name: string }[];
  rules: Rule[];
  running: boolean;
  model: string;
  id: number;
  port: number;
  run: (fn: () => Promise<unknown>, msg?: string) => unknown;
}) {
  const [draft, set] = useState<Rule>({
      ID: 0,
      Provider: id,
      Alias: "coding",
      Model: model,
      Priority: 0,
      Weight: 1,
      Input: 0,
      Cache: 0,
      Output: 0,
    }),
    [remove, ask] = useState(0);
  const api = window.go.main.Desktop;
  return (
    <article>
      <h2>别名路由</h2>
      <p>
        用同一个别名添加多条线路即可故障切换。优先级数字小的先用，同级按每把密钥的权重轮询。请只组合协议兼容、允许共享请求内容的供应商。
      </p>
      {rules.map((r) => (
        <div className="row key" key={r.ID}>
          <b>{r.Alias}</b>→
          <span className="grow">
            {providers.find((p) => p.ID === r.Provider)?.Name} / {r.Model}
          </span>
          <small>
            优先级 {r.Priority} · 权重 {r.Weight}
          </small>
          <button onClick={() => set(r)}>编辑</button>
          <button
            onClick={() =>
              remove === r.ID
                ? run(() => api.DeleteRoute(r.ID), "已删除线路")
                : ask(r.ID)
            }
          >
            {remove === r.ID ? "确认删除" : "删除"}
          </button>
        </div>
      ))}
      {providers.length > 0 && (
        <>
          <div className="fields">
            客户端别名
            <input
              value={draft.Alias}
              onChange={(e) => set({ ...draft, Alias: e.target.value })}
            />
            供应商
            <select
              value={draft.Provider}
              onChange={(e) => set({ ...draft, Provider: +e.target.value })}
            >
              <option value={0}>请选择</option>
              {providers.map((p) => (
                <option key={p.ID} value={p.ID}>
                  {p.Name}
                </option>
              ))}
            </select>
            上游模型
            <input
              value={draft.Model}
              onChange={(e) => set({ ...draft, Model: e.target.value })}
            />
            单价 / 百万
            <div>
              {(["Input", "Cache", "Output"] as const).map((k, i) => (
                <label key={k} style={{ display: "inline-grid", width: "33%" }}>
                  {["输入 $", "缓存 $", "输出 $"][i]}
                  <input
                    type="number"
                    min="0"
                    step="any"
                    value={draft[k]}
                    onChange={(e) => set({ ...draft, [k]: +e.target.value })}
                  />
                </label>
              ))}
              <small>全为 0 表示未配置。缓存无折扣时请填输入单价。</small>
            </div>
            优先级 · 权重
            <div className="row">
              <input
                type="number"
                value={draft.Priority}
                onChange={(e) => set({ ...draft, Priority: +e.target.value })}
              />
              <input
                type="number"
                value={draft.Weight}
                onChange={(e) => set({ ...draft, Weight: +e.target.value })}
              />
            </div>
          </div>
          <div className="row">
            <button
              disabled={!draft.Provider || !draft.Model || !draft.Alias}
              onClick={() =>
                run(
                  () => api.SaveRoute(draft),
                  "已保存，同名同模型线路更新权重",
                )
              }
            >
              保存线路
            </button>
            <button
              className="primary"
              disabled={running || !rules.length}
              onClick={() =>
                run(() => api.Start(-1, "", port), "别名路由已启用")
              }
            >
              按别名启动 · {port}
            </button>
          </div>
        </>
      )}
    </article>
  );
}
