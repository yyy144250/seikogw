import type { DesktopUI } from "./useDesktop";
import { logo } from "./common";
import { useRef, useState } from "react";
import { Check, ChevronDown, Cpu, Search, RefreshCw, X } from "lucide-react";

type Props = {
  sources?: DesktopUI;
  name: string;
  value: string;
  provider: string;
  options?: string[];
  busy: boolean;
  error: string;
  locked: boolean;
  refresh?: () => Promise<void>;
  change: (m: string) => void;
};
export function ModelPicker({
  sources,
  name,
  value,
  provider,
  options,
  busy,
  error,
  locked,
  refresh,
  change,
}: Props) {
  const dialog = useRef<HTMLDialogElement>(null);
  const [query, search] = useState("");
  const term = query.trim();
  const hits = options?.filter((m) =>
    m.toLowerCase().includes(term.toLowerCase()),
  );
  function select(m: string) {
    if (busy) return;
    change(m);
    dialog.current?.close();
  }
  return (
    <>
      <button
        className="modelChoice"
        disabled={busy || locked}
        aria-haspopup="dialog"
        aria-label={name + " 模型 " + value}
        onClick={() => {
          search("");
          dialog.current?.showModal();
          dialog.current?.querySelector("input")?.focus();
          if (!options && refresh) void refresh();
        }}
      >
        <Cpu />
        <span>{value || "选择模型"}</span>
        {!locked && <ChevronDown />}
      </button>
      <dialog
        ref={dialog}
        className="modelMenu"
        aria-label={name + " 选择模型"}
        onClick={(e) => {
          if (e.target === dialog.current) dialog.current.close();
        }}
      >
        <div>
          <div className="row">
            <Search />
            <input
              placeholder={refresh ? "搜索或输入模型 ID" : "搜索路由别名"}
              value={query}
              onChange={(e) => search(e.target.value)}
              onKeyDown={(e) => {
                if (e.nativeEvent.isComposing || e.key !== "Enter") return;
                const m =
                  hits?.find((v) => v === term) ??
                  (hits?.length === 1 ? hits[0] : refresh ? term : "");
                if (m) select(m);
              }}
            />
            <button aria-label="关闭" onClick={() => dialog.current?.close()}>
              <X />
            </button>
          </div>
          {sources && (
            <div
              className="sources pickerSources"
              aria-label="切换当前待接入供应商"
            >
              {sources.rows.map((p) => (
                <button
                  key={p.ID}
                  disabled={busy || !p.Enabled}
                  aria-pressed={p.ID === sources.id}
                  onClick={() => {
                    sources.choose(p.ID);
                    search("");
                    if (!sources.catalog(p.ID))
                      void sources.refreshModels(p.ID);
                    dialog.current?.querySelector("input")?.focus();
                  }}
                >
                  {logo(p.URL)}
                  {p.Name}
                  <small>{sources.catalog(p.ID)?.length ?? ""}</small>
                </button>
              ))}
            </div>
          )}
          <div className="row">
            <small className="grow">
              {name} · {provider} ·{" "}
              {busy ? "加载中…" : (hits?.length ?? 0) + " 个模型"}
            </small>
            {refresh && (
              <button disabled={busy} onClick={refresh}>
                <RefreshCw />
                刷新
              </button>
            )}
          </div>
          {error && <p role="alert">{error}</p>}
          <div className="results">
            {hits?.map((m) => (
              <button
                key={m}
                disabled={busy}
                aria-pressed={m === value}
                onClick={() => select(m)}
              >
                <Cpu />
                <span>{m}</span>
                {m === value && <Check />}
              </button>
            ))}
            {!busy && !hits?.length && (
              <p>{term ? "没有匹配结果" : "暂无可选模型"}</p>
            )}
            {refresh && term && !options?.includes(term) && (
              <button disabled={busy} onClick={() => select(term)}>
                使用自定义 ID · {term}
              </button>
            )}
          </div>
        </div>
      </dialog>
    </>
  );
}
