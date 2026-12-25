import { useLayoutEffect, useRef, type ReactNode } from "react";

const positions = new Map<number, number>();

// The previous page is unmounted: polling stops, credentials and open
// dialogs are discarded. Restore after async content has actually arrived.
export function PageSection({
  page,
  children,
}: {
  page: number;
  children: ReactNode;
}) {
  const ref = useRef<HTMLElement>(null);
  useLayoutEffect(() => {
    const el = ref.current!;
    const target = positions.get(page) || 0;
    const events = ["tray-jump", "pointerdown", "wheel", "touchstart", "keydown"] as const;
    const stop = () => {
      observer.disconnect();
      window.clearTimeout(timer);
      for (const event of events) el.removeEventListener(event, stop, true);
    };
    const restore = () => {
      el.scrollTop = target;
      if (el.scrollTop >= target - 1) stop();
    };
    const observer = new ResizeObserver(restore);
    const timer = window.setTimeout(stop, 5000);
    if (target > 0 && el.firstElementChild) {
      for (const event of events) el.addEventListener(event, stop, true);
      observer.observe(el.firstElementChild);
      restore();
    } else stop();
    return () => {
      positions.set(page, el.scrollTop);
      stop();
    };
  }, [page]);
  return <section ref={ref}>{children}</section>;
}
