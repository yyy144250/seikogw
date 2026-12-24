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
export function Panel({ title, close, children }: Props) {
  return (
    <Dialog title={title} close={close} className="activityPanel">
      <div className="row panelHead">
        <h2 className="grow">{title}</h2>
        <button autoFocus onClick={close}>
          关闭
        </button>
      </div>
      {children}
    </Dialog>
  );
}
