// routes.tsx：别名路由页。同一别名可配置多条线路，用于优先级、权重和故障切换。
import { useState, useRef } from "react";
export type Rule = {
  Account?: number; // 绑定的密钥 ID。0 或省略表示全部启用密钥
  Input: number; // 每百万输入 Token 的美元单价
  Cache: number; // 每百万缓存读取 Token 的美元单价
  Output: number; // 每百万输出 Token 的美元单价
  ID: number; // 线路 ID。0 表示新建
  Provider: number; // 供应商 ID
  Alias: string; // 客户端使用的模型别名
  Model: string; // 发给上游的真实模型名
  Priority: number; // 优先级，数字越小越先使用
  Weight: number; // 同优先级内的流量权重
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
  providers: {
    ID: number;
    Name: string;
    Keys: { ID: number; Name: string; Enabled: boolean; Source: string }[];
  }[];
  rules: Rule[];
  running: boolean;
  model: string;
  id: number;
  port: number;
  run: (fn: () => Promise<unknown>, msg?: string) => unknown;
}) {
  const [strategy, mode] = useState("");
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
  const editor = useRef<HTMLInputElement>(null);
  function focus() {
    requestAnimationFrame(() => editor.current?.focus());
  }
  function prepare(alias: string, priority: number) {
    set({
      ID: 0,
      Alias: alias,
      Provider: id,
      Model: "",
      Priority: priority,
      Weight: 1,
      Input: 0,
      Cache: 0,
      Output: 0,
    });
    focus();
  }
  const api = window.go.main.Desktop;
  return (
    <article>
      <h2 className="strategyHeading">别名路由</h2>
      {!running && (
        <>
          <div className="sources">
            {[
              ["", "加权轮询"],
              ["cost", "低价优先"],
              ["speed", "速度优先"],
            ].map(([key, label]) => (
              <button
                key={key}
                aria-pressed={key === strategy}
                onClick={() => mode(key)}
              >
                {key === strategy ? "✓ " : ""}
                {label}
              </button>
            ))}
          </div>
          <small>
            {strategy === "cost"
              ? "同级按 4 份输入、1 份输出估价，缺价线路后选。"
              : strategy === "speed"
                ? "同级先采样，再按首段延迟的移动平均值选择。样本 5 分钟后过期。"
                : "同级按权重分配。"}{" "}
            策略只在本次启动生效。
          </small>
        </>
      )}
      <p>
        用同一个别名添加多条线路即可故障切换。优先级数字小的先用，同级再按所选策略分配。请只组合协议兼容、允许共享请求内容的供应商。
      </p>
      <div className="row">
        <h2 className="grow">
          路由组 · {new Set(rules.map((r) => r.Alias)).size}
        </h2>
        <button onClick={() => prepare("", 0)}>新建组</button>
      </div>
      {[...new Set(rules.map((r) => r.Alias))].map((alias) => {
        const members = rules
          .filter((r) => r.Alias === alias)
          .sort((a, b) => a.Priority - b.Priority);
        const lowest = members[0].Priority;
        const last = members[members.length - 1].Priority;
        return (
          <details open className="routeGroup" key={alias}>
            <summary>
              {alias} · {members.length} 条线路 ·{" "}
              {last > lowest
                ? "主备切换"
                : members.length > 1
                  ? "加权轮询"
                  : "单线路"}
            </summary>
            {members.map((r) => (
              <div className="row key" key={r.ID}>
                <small>
                  {r.Priority === lowest ? "首选" : "备用"} · P{r.Priority}
                </small>
                <span className="grow">
                  {providers.find((p) => p.ID === r.Provider)?.Name} / {r.Model}{" "}
                  ·{" "}
                  {r.Account
                    ? providers
                        .find((p) => p.ID === r.Provider)
                        ?.Keys.find((k) => k.ID === r.Account)?.Name ||
                      "账号 #" + r.Account
                    : "全部启用账号"}
                </span>
                <small>权重 {r.Weight}</small>
                <button
                  onClick={() => {
                    set(r);
                    focus();
                  }}
                >
                  编辑
                </button>
                <button
                  onClick={() =>
                    remove === r.ID
                      ? run(async () => {
                          await api.DeleteRoute(r.ID);
                          ask(0);
                          if (draft.ID === r.ID) prepare("", 0);
                        }, "已删除线路")
                      : ask(r.ID)
                  }
                >
                  {remove === r.ID ? "确认删除" : "删除"}
                </button>
              </div>
            ))}
            <div className="sources">
              <button onClick={() => prepare(alias, lowest)}>添加同级</button>
              <button
                disabled={last >= 100}
                onClick={() => prepare(alias, last + 1)}
              >
                添加备用
              </button>
            </div>
          </details>
        );
      })}
      {providers.length > 0 && (
        <>
          <h2 className="routeEditorHeading">{draft.ID ? "编辑线路 #" + draft.ID : "添加线路"}</h2>
          <div className="fields">
            客户端别名
            <input
              ref={editor}
              value={draft.Alias}
              onChange={(e) => set({ ...draft, Alias: e.target.value })}
            />
            供应商
            <select
              value={draft.Provider}
              onChange={(e) =>
                set({ ...draft, Provider: +e.target.value, Account: 0 })
              }
            >
              <option value={0}>请选择</option>
              {providers.map((p) => (
                <option key={p.ID} value={p.ID}>
                  {p.Name}
                </option>
              ))}
            </select>
            使用账号
            <div className="sources">
              <button
                aria-pressed={!draft.Account}
                onClick={() => set({ ...draft, Account: 0 })}
              >
                {!draft.Account ? "✓ " : ""}全部启用账号
              </button>
              {providers
                .find((p) => p.ID === draft.Provider)
                ?.Keys.map((k) => (
                  <button
                    key={k.ID}
                    disabled={!k.Enabled || k.Source === "pending"}
                    aria-pressed={draft.Account === k.ID}
                    onClick={() => set({ ...draft, Account: k.ID })}
                  >
                    {draft.Account === k.ID ? "✓ " : ""}
                    {k.Name || "#" + k.ID}
                  </button>
                ))}
            </div>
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
              disabled={
                !draft.Provider ||
                !draft.Model ||
                !draft.Alias ||
                rules.some(
                  (r) =>
                    r.ID !== draft.ID &&
                    r.Provider === draft.Provider &&
                    r.Model === draft.Model &&
                    (r.Account || 0) === (draft.Account || 0) &&
                    r.Alias === draft.Alias,
                )
              }
              onClick={() =>
                run(async () => {
                  await api.SaveRoute(draft);
                  set({ ...draft, ID: 0, Model: "" });
                }, "线路已保存")
              }
            >
              保存线路
            </button>
            <button
              className="primary"
              disabled={running || !rules.length}
              onClick={() =>
                run(() => api.StartRoutes(port, strategy), "别名路由已启用")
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
