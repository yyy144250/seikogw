import { backShortcut } from "./viewState";
import { X } from "lucide-react";
import { useLayoutEffect, useRef, type ReactNode } from "react";

type Props = { title: string; close: () => void; children: ReactNode };

// Native dialogs trap focus and stack above other dialogs. Escape dismisses
// just the top one. Return focus without moving the document beneath it.
export function Dialog({
  title,
  children,
  close,
  busy = false,
  className = "formDialog",
  dismissOutside = false,
}: Props & {
  busy?: boolean;
  className?: string;
  dismissOutside?: boolean;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  useLayoutEffect(() => {
    const el = ref.current!;
    const trigger = document.activeElement;
    el.showModal();
    el.querySelector<HTMLElement>("[data-initial-focus=true]")?.focus({
      preventScroll: true,
    });
    return () => {
      el.close();
      if (trigger instanceof HTMLElement && trigger.isConnected)
        trigger.focus({ preventScroll: true });
    };
  }, []);
  return (
    <dialog
      ref={ref}
      className={className}
      aria-label={title}
      onKeyDown={(e) => {
        if (!e.currentTarget.classList.contains("activityPanel")) return;
        const field =
          e.target instanceof Element &&
          !!e.target.closest(
            "input:not([type=checkbox]), textarea, select, [contenteditable]",
          );
        if (backShortcut(e.nativeEvent, busy || field)) {
          e.preventDefault();
          e.stopPropagation();
          close();
        }
      }}
      onCancel={(e) => {
        e.preventDefault();
        e.stopPropagation();
        if (!busy) close();
      }}
      onClick={(e) => {
        if (dismissOutside && !busy && e.currentTarget === e.target) close();
      }}
    >
      {children}
    </dialog>
  );
}
export function Panel({
  title,
  close,
  children,
  toolbar,
  scrollKey,
}: Props & {
  toolbar?: ReactNode;
  scrollKey?: unknown;
}) {
  const body = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    body.current!.scrollTop = 0;
  }, [scrollKey]);
  return (
    <Dialog
      title={title}
      close={close}
      className={toolbar ? "activityPanel withTools" : "activityPanel"}
    >
      <div className="row panelHead">
        <h2 className="grow" title={title}>
          {title}
        </h2>
        <button
          className="bare"
          aria-label="关闭"
          title="关闭 (Esc)"
          data-initial-focus="true"
          onClick={close}
        >
          <X />
        </button>
      </div>
      {toolbar}
      <div className="panelBody" ref={body}>
        {children}
      </div>
    </Dialog>
  );
}
