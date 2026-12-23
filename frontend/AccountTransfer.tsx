import { useState } from "react";
import { api, type AccountBundle } from "./desktop";
import type { DesktopUI } from "./useDesktop";
export function AccountTransfer({ run, busy, copy, nav }: DesktopUI) {
  const [text, set] = useState(""),
    [preview, show] = useState<AccountBundle>();
  return (
    <article className="routeEditor">
      <h2>账号配置迁移</h2>
      <p>
        仅包含供应商名称、地址、账号备注与 ChatGPT
        授权数量。请先核对地址和备注中没有敏感信息。导入时全部停用，同名供应商会取消整批导入。
      </p>
      <div className="row">
        <button
          disabled={busy}
          onClick={() =>
            run(async () => {
              show(undefined);
              set(await api().ExportAccounts());
            })
          }
        >
          生成配置
        </button>
        <button
          disabled={!text}
          onClick={() => run(() => copy(text), "已复制")}
        >
          复制
        </button>
        <button
          disabled={!text || busy}
          onClick={() =>
            run(async () => show(await api().ImportAccounts(text, false)))
          }
        >
          预览导入
        </button>
      </div>
      <textarea
        aria-label="账号配置"
        placeholder="在此粘贴导出的 JSON"
        rows={5}
        disabled={busy}
        value={text}
        onChange={(e) => {
          set(e.target.value);
          show(undefined);
        }}
      />
      {preview && (
        <>
          <b>
            {preview.Providers.length} 家供应商 · {preview.ChatGPT} 个 ChatGPT
            账号需重新授权
          </b>
          {preview.Providers.map((p, i) => (
            <small key={i}>
              {p.Name} · {p.URL} · {p.Labels?.join("、")}
            </small>
          ))}
          <button
            disabled={busy}
            onClick={() =>
              run(async () => {
                await api().ImportAccounts(text, true);
                show(undefined);
                set("");
                nav(1);
              }, "请核对地址、补填密钥后启用，订阅需重新登录")
            }
          >
            确认导入并前往供应商
          </button>
        </>
      )}
    </article>
  );
}
