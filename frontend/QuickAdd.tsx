import { Plus } from "lucide-react";

import { presets } from "./common";
import type { DesktopUI } from "./useDesktop";
export function QuickAdd({ add }: Pick<DesktopUI, "add">) {
  return (
    <>
      <div className="section">
        <h2>快速添加供应商</h2>
        <button className="link" onClick={() => add()}>
          <Plus />
          自定义接入
        </button>
      </div>
      <div className="cards">
        {presets.map(([n, url, img]) => (
          <button key={n} onClick={() => add(n, url)}>
            <img src={img} />
            <div className="grow">
              <b>{n}</b>
              <small>{new URL(url).host}</small>
            </div>
            <Plus />
          </button>
        ))}
      </div>
    </>
  );
}
