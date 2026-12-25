import { Pin as PinIcon, PinOff, Puzzle, type LucideIcon } from "lucide-react";
import { Panel } from "./Panel";
import {
  extensionPages,
  pages,
  Page,
  optionalPages,
  sidebarGroups,
  type ExtensionActions,
  type Pin,
} from "./navigation";
import "./styles/more.css";

const info = {
  [Page.accounts]: "供应商 · 查看账号用量与剩余额度",
  [Page.routes]: "模型库 · 配置路由组和备用线路",
  [Page.devices]: "网关 · 连接其他设备和共享资源",
  [Page.health]: "供应商 · 查看线路表现和质量抽查",
  [Page.bench]: "项目分析 · 用工程任务复核代码改动",
};

export function MoreFeatures({
  pins,
  save,
  close,
  nav,
  extensions = [],
  manageExtensions,
  saved,
}: ExtensionActions & {
  pins: Pin[];
  saved: boolean;
  save: (items: Pin[]) => void;
  close: () => void;
  nav: (id: number) => void;
}) {
  const open = (run: () => void) => {
    close();
    run();
  };
  function row(
    id: Pin,
    title: string,
    Icon: LucideIcon,
    description: string,
    run: () => void,
  ) {
    const pinned = pins.includes(id);
    return (
      <div className="featureRow" key={typeof id + ":" + id}>
        <button className="bare" onClick={() => open(run)}>
          <Icon />
          <span>
            {title}
            <small>{description}</small>
          </span>
        </button>
        <button
          aria-label={"固定" + title}
          aria-pressed={pinned}
          onClick={() =>
            save(pinned ? pins.filter((i) => i !== id) : [...pins, id])
          }
        >
          {pinned ? <PinOff /> : <PinIcon />}
          {pinned ? "已固定" : "固定"}
        </button>
      </div>
    );
  }
  return (
    <Panel
      title="更多功能"
      close={close}
      toolbar={
        <div className="panelTools row">
          <small role="status">
            {saved
              ? "固定常用功能后，可从侧栏直接打开。"
              : "本次更改仅在当前窗口有效。"}
          </small>
          <button
            className="bare"
            disabled={!pins.length}
            onClick={() => save([])}
          >
            恢复默认布局
          </button>
        </div>
      }
    >
      <div className="features">
        {optionalPages.map((id) =>
          row(id, pages[id][0], pages[id][1], info[id], () => nav(id)),
        )}
        {manageExtensions && (
          <div className="row">
            <h2 className="grow">扩展</h2>
            <button className="bare" onClick={() => open(manageExtensions)}>
              管理扩展
            </button>
          </div>
        )}
        {extensionPages(extensions).map((x) =>
          row(
            x.id,
            x.title,
            Puzzle,
            x.title === x.owner ? "本地扩展" : "来自 " + x.owner,
            x.run,
          ),
        )}
        <details>
          <summary>其他内置入口</summary>
          <div className="row">
            {[
              ...sidebarGroups().flatMap(([, ids]) => ids),
              Page.gateway,
              Page.settings,
            ].map((id) => (
              <button key={id} onClick={() => open(() => nav(id))}>
                {pages[id][0]}
              </button>
            ))}
          </div>
        </details>
      </div>
    </Panel>
  );
}
