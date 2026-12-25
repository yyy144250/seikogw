// QuickAdd.tsx：从常用供应商模板快速添加地址，保存后再展开填写密钥。
import { useState } from "react";
import { Plus, ChevronLeft, Check, Search } from "lucide-react";
import { presets } from "./common";
import type { DesktopUI } from "./useDesktop";

export function QuickAdd({
  add,
  rows,
  back,
}: Pick<DesktopUI, "add" | "rows"> & { back: () => void }) {
  const [query, set] = useState("");
  const term = query.trim().toLowerCase();
  const matches = presets.filter(([name, url, , group, alias]) =>
    [name, url, group, alias].some((s) => s.toLowerCase().includes(term)),
  );
  const address = /^https?:\/\/[^\s?#@]+$/i.test(query.trim())
    ? query.trim()
    : "";
  return (
    <div className="directory providerDirectory">
      <div className="row providerSearchBar">
        <button onClick={back}>
          <ChevronLeft />
          返回供应商
        </button>
        <label className="providerSearch">
          <Search aria-hidden="true" />
          <input
            className="grow"
            type="search"
            aria-label="查找供应商"
            placeholder="查找供应商、域名或粘贴 API 地址"
            value={query}
            onChange={(e) => set(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Escape") set("");
            }}
          />
        </label>
        <button className="providerLink" onClick={() => add("", address)}>
          <Plus />
          自定义供应商
        </button>
      </div>
      {[...new Set(matches.map((p) => p[3]))].map((group) => (
        <div className="providerGroup" key={group}>
          <h2>{group}</h2>
          <div className="cards">
            {matches
              .filter((p) => p[3] === group)
              .map(([name, url, img]) => {
                const saved = rows.some(
                  (p) => p.URL.replace(/\/+$/, "") === url,
                );
                return (
                  <button key={url} title={url} onClick={() => add(name, url)}>
                    <img src={img} alt="" />
                    <span className="grow">
                      <b>{name}</b>
                      <small>{new URL(url).host}</small>
                    </span>
                    {saved ? <Check aria-label="已添加" /> : <Plus />}
                  </button>
                );
              })}
          </div>
        </div>
      ))}
      {!matches.length && (
        <p className="providerEmpty" role="status">
          {address
            ? "点击「自定义供应商」使用此地址。"
            : "没有匹配的供应商。试试其他关键词，或添加自定义供应商。"}
        </p>
      )}
    </div>
  );
}
