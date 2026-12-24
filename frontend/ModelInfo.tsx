import { api, type PublishedModel, type Price } from "./desktop";
import type { DesktopUI } from "./useDesktop";
const zero = { Input: 0, Cache: 0, Output: 0 };
export function ModelInfo({ m, ui }: { m: PublishedModel; ui: DesktopUI }) {
  const v = m.Meta,
    p = v.Price;
  if (m.ID.startsWith("group/")) return <small>{m.ID}</small>;
  function save(price: Price, clear = false) {
    ui.run(() => api().SetModelPrice(m.ID, price, clear), "已更新单价");
  }
  return (
    <details>
      <summary>
        {[
          v.Display !== m.Name && v.Display,
          v.Version,
          ...(v.Capabilities || []),
          m.Source.Plan
            ? "订阅"
            : p
              ? "$" + p.Input + " / " + p.Output + " · 输入 / 输出"
              : "未计价",
        ]
          .filter(Boolean)
          .join(" · ")}
      </summary>
      <small>{m.ID}</small>
      <small>
        {v.Owner || m.Source.Label} · 上下文 {m.Context || "未知"}{" "}
        {v.ReferenceWindow
          ? "（参考）"
          : v.Window
            ? "（上游）"
            : m.Context
              ? "（预设）"
              : ""}{" "}
        · 最大输出 {v.MaxOutput || "未知"} ·{" "}
        {v.Updated ? new Date(v.Updated * 1000).toLocaleString() : "仅有 ID"}
      </small>
      {v.ReferenceAt > 0 && (
        <small>
          {v.Release && "发布于 " + v.Release + " · "}缺失字段参考 models.dev ·{" "}
          {new Date(v.ReferenceAt * 1000).toLocaleDateString()}
        </small>
      )}
      {!!m.Source.Provider && (
        <div>
          <small>
            {v.Local
              ? "本地覆盖"
              : v.ReferencePrice
                ? "参考估价"
                : p
                  ? "上游报价"
                  : "可设置本地报价"}{" "}
            · 美元 / 百万 Token，缓存留空按普通输入计
          </small>
          <form
            key={JSON.stringify(p)}
            style={{
              position: "static",
              width: "auto",
              padding: "8px 0",
              boxShadow: "none",
            }}
            onSubmit={(e) => {
              e.preventDefault();
              const f = new FormData(e.currentTarget);
              save({
                Input: Number(f.get("Input")),
                Output: Number(f.get("Output")),
                Cache: Number(f.get("Cache") || f.get("Input")),
              });
            }}
          >
            {(["Input", "Cache", "Output"] as const).map((k, i) => (
              <label key={k}>
                {["输入", "缓存", "输出"][i]}
                <input
                  type="number"
                  name={k}
                  min={0}
                  step="any"
                  required={k !== "Cache"}
                  defaultValue={p?.[k]}
                />
              </label>
            ))}
            <button disabled={ui.busy}>保存单价</button>
            {v.Local && (
              <button type="button" onClick={() => save(zero, true)}>
                取消覆盖
              </button>
            )}
          </form>
        </div>
      )}
    </details>
  );
}
