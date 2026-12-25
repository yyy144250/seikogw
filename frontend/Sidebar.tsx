import { useLayoutEffect, useRef } from "react";
import { groups, pages, Page } from "./navigation";

export function Sidebar({
  page,
  nav,
  pending,
  active,
  status,
  address,
}: {
  page: number;
  nav: (page: number) => void;
  pending: number;
  active: boolean;
  status: string;
  address: string;
}) {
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
  }, [page]);

  return (
    <aside>
      <div className="brand">SeikoGW</div>
      <nav className="sideNav" ref={menu} aria-label="主导航">
        {groups.map(([name, ids]) => (
          <div key={name} role="group" aria-label={name}>
            <div className="navLabel">{name}</div>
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
      </nav>
      <button className="status" onClick={() => nav(Page.gateway)}>
        <em className={active ? "green" : ""} />
        <span>
          网关{status}
          <small>{address}</small>
        </span>
      </button>
    </aside>
  );
}
