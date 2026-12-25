import { useLayoutEffect, useRef, useState } from "react";
import {
  groups,
  pages,
  Page,
  sidebarGroups,
  readPins,
  extensionPages,
  type ExtensionActions,
  type Pin,
} from "./navigation";

import { Ellipsis, Puzzle } from "lucide-react";
import { MoreFeatures } from "./MoreFeatures";

const prefs = "seiko.sidebar.pins.v1";
function initialPins() {
  try {
    return readPins(localStorage.getItem(prefs));
  } catch {
    return [];
  }
}

export function Sidebar({
  page,
  nav,
  pending,
  active,
  status,
  address,
  extensions = [],
  manageExtensions,
}: ExtensionActions & {
  page: number;
  nav: (page: number) => void;
  pending: number;
  active: boolean;
  status: string;
  address: string;
}) {
  const [more, setMore] = useState(false);
  const [pins, setPins] = useState(initialPins);
  const [saved, setSaved] = useState(true);
  const pinned = extensionPages(extensions, pins);
  function save(items: Pin[]) {
    setPins(items);
    try {
      localStorage.setItem(prefs, JSON.stringify(items));
      setSaved(true);
    } catch {
      setSaved(false);
    }
  }
  const menu = useRef<HTMLElement>(null);
  useLayoutEffect(() => {
    // A shortcut or a link in the content area may select an offscreen item.
    const el = menu.current!;
    const reveal = () => {
      const current = el.querySelector('[aria-current="page"]');
      if (!current) return;
      const frame = el.getBoundingClientRect();
      const group = current.closest('[role="group"]');
      const target =
        group && group.getBoundingClientRect().height + 24 <= frame.height
          ? group
          : current;
      const item = target.getBoundingClientRect();
      if (item.top < frame.top + 8 || item.bottom > frame.bottom - 8)
        target.scrollIntoView({ block: "nearest" });
    };
    reveal();
    const observer = new ResizeObserver(reveal);
    observer.observe(el);
    return () => observer.disconnect();
  }, [page, pins]);

  return (
    <>
      <aside>
        <div className="brand">SeikoGW</div>
        <nav className="sideNav" ref={menu} aria-label="主导航">
          {sidebarGroups(pins).map(([name, ids], index) => (
            <div key={name} role="group" aria-label={name}>
              <div
                className="navLabel"
                data-active={
                  groups[index][1].includes(page) &&
                  !ids.includes(page) &&
                  page !== Page.gateway
                }
              >
                {name}
              </div>
              {ids.map((i) => {
                const [title, Icon] = pages[i];
                return (
                  <button
                    key={i}
                    aria-current={page === i ? "page" : undefined}
                    onClick={() => nav(i)}
                  >
                    <Icon />
                    {title}
                    {i === Page.tasks && pending > 0 && (
                      <small role="status">待处理 {pending}</small>
                    )}
                  </button>
                );
              })}
            </div>
          ))}
          {pinned.length > 0 && (
            <div role="group" aria-label="扩展">
              <div className="navLabel">扩展</div>
              {pinned.map((x) => (
                <button
                  key={x.id}
                  className="extensionPin"
                  title={x.owner + " · " + x.title}
                  onClick={x.run}
                >
                  <Puzzle />
                  <span>{x.title}</span>
                </button>
              ))}
            </div>
          )}
        </nav>
        <button
          className="openMore"
          aria-haspopup="dialog"
          onClick={() => setMore(true)}
        >
          <Ellipsis />
          更多功能
        </button>
        <button
          className="status"
          aria-current={page === Page.gateway ? "page" : undefined}
          onClick={() => nav(Page.gateway)}
        >
          <em className={active ? "green" : ""} />
          <span>
            网关{status}
            <small>{address}</small>
          </span>
        </button>
      </aside>
      {more && (
        <MoreFeatures
          close={() => setMore(false)}
          nav={nav}
          pins={pins}
          save={save}
          saved={saved}
          extensions={extensions}
          manageExtensions={manageExtensions}
        />
      )}
    </>
  );
}
