// DirectoryPicker.tsx：从已发布目录中多选模型，供 WorkBuddy 等支持多模型的客户端使用。
import type { PublishedModel } from "./desktop";
import { pickerBounds } from "./viewState";
import { useEffect, useRef, useState } from "react";
import { Check, ChevronDown, Layers, Search, X } from "lucide-react";
import { batch, move } from "./selection";
import "./styles/directory.css";
type Props = {
  name: string;
  models: PublishedModel[];
  value: string[];
  multiple?: boolean;
  emptyLabel?: string;
  disabled?: boolean;
  change: (ids: string[]) => void;
};
export function DirectoryPicker({
  name,
  models,
  value,
  multiple,
  emptyLabel,
  disabled,
  change,
}: Props) {
  const dialog = useRef<HTMLDialogElement>(null);
  const trigger = useRef<HTMLButtonElement>(null);
  function place() {
    if (dialog.current && trigger.current)
      Object.assign(
        dialog.current.style,
        pickerBounds(
          trigger.current.getBoundingClientRect(),
          innerWidth,
          innerHeight,
        ),
      );
  }
  useEffect(() => {
    function reposition() {
      if (dialog.current?.open) place();
    }
    window.addEventListener("resize", reposition);
    return () => window.removeEventListener("resize", reposition);
  }, []);
  const [query, search] = useState(""),
    [ids, set] = useState<string[]>([]),
    [ordered, sort] = useState(false);
  const term = query.toLowerCase().trim();
  const hits = models.filter((m) =>
    (m.ID + " " + m.Source.Label + " " + m.Name).toLowerCase().includes(term),
  );
  const groups = new Map<string, PublishedModel[]>();
  for (const m of hits) {
    const k = m.Source.Label;
    if (!groups.has(k)) groups.set(k, []);
    groups.get(k)!.push(m);
  }
  const current = models.find((m) => m.ID === value[0]);
  function save(next: string[]) {
    dialog.current?.close();
    change(next);
  }
  return (
    <>
      <button
        ref={trigger}
        className="modelChoice"
        aria-haspopup="dialog"
        aria-label={name + " 模型列表"}
        disabled={disabled}
        title={current?.Source.Label}
        onClick={() => {
          const d = dialog.current!;
          search("");
          sort(false);
          set(value.filter((id) => models.some((m) => m.ID === id)));
          place();
          d.showModal();
          d.querySelector("input")?.focus();
        }}
      >
        <Layers />
        <span>
          {multiple
            ? value.length
              ? "已选 " + value.length + " 个模型"
              : emptyLabel || "选择模型列表"
            : current?.Name || value[0] || "选择模型"}
        </span>
        <ChevronDown />
      </button>
      <dialog
        className="directoryPopup"
        ref={dialog}
        aria-label={name + " 的模型"}
        onClick={(e) => {
          if (e.target === dialog.current) dialog.current.close();
        }}
      >
        <div>
          <div className="row">
            <b className="grow">
              {name} · {multiple ? "模型列表" : "选择模型"}
            </b>
            {multiple && (
              <button onClick={() => sort(!ordered)}>
                {ordered ? "全部" : "已选与排序"}
              </button>
            )}
            <button aria-label="关闭" onClick={() => dialog.current?.close()}>
              <X />
            </button>
          </div>
          {!ordered && (
            <div className="row">
              <Search />
              <input
                placeholder="查找模型或账号"
                value={query}
                onChange={(e) => search(e.target.value)}
                onKeyDown={(e) => {
                  if (
                    !e.nativeEvent.isComposing &&
                    e.key === "Enter" &&
                    hits.length === 1
                  ) {
                    const id = hits[0].ID;
                    multiple ? set(batch(ids, [id])) : save([id]);
                  }
                }}
              />
            </div>
          )}
          <div className="directoryList">
            {ordered
              ? ids.map((id, i) => (
                  <div className="row" key={id}>
                    <small className="grow">{id}</small>
                    <button disabled={!i} onClick={() => set(move(ids, i, -1))}>
                      ↑
                    </button>
                    <button
                      disabled={i === ids.length - 1}
                      onClick={() => set(move(ids, i, 1))}
                    >
                      ↓
                    </button>
                    <button onClick={() => set(batch(ids, [id]))}>移除</button>
                  </div>
                ))
              : [...groups].map(([label, group]) => {
                  const selected = group.filter((m) =>
                    ids.includes(m.ID),
                  ).length;
                  return (
                    <details key={label} open>
                      <summary>
                        {label} · {selected}/{group.length}
                        {multiple && (
                          <button
                            onClick={(e) => {
                              e.preventDefault();
                              set(
                                batch(
                                  ids,
                                  group.map((m) => m.ID),
                                ),
                              );
                            }}
                          >
                            {selected === group.length
                              ? "取消本组"
                              : "选中本组"}
                          </button>
                        )}
                      </summary>
                      {group.map((m) => (
                        <button
                          key={m.ID}
                          title={m.ID}
                          aria-pressed={ids.includes(m.ID)}
                          onClick={() =>
                            multiple ? set(batch(ids, [m.ID])) : save([m.ID])
                          }
                        >
                          <span>{m.Name}</span>
                          <small>
                            {m.Context ? m.Context / 1000 + "K" : ""}
                          </small>
                          {ids.includes(m.ID) && <Check />}
                        </button>
                      ))}
                    </details>
                  );
                })}
            {!(ordered ? ids : hits).length && (
              <p>
                {term || ordered ? "没有匹配项" : "请先到供应商同步兼容模型"}
              </p>
            )}
          </div>
          {multiple && (
            <div className="row">
              <small className="grow">已选 {ids.length} 项</small>
              <button onClick={() => set([])}>清空</button>
              <button
                onClick={() =>
                  set([...new Set([...ids, ...hits.map((m) => m.ID)])])
                }
              >
                选中全部匹配
              </button>
              <button
                title={!ids.length ? "请先选择模型" : undefined}
                disabled={!ids.length}
                className="primary"
                onClick={() => save(ids)}
              >
                确定
              </button>
            </div>
          )}
        </div>
      </dialog>
    </>
  );
}
