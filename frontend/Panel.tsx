import { useEffect, useRef, type ReactNode } from "react";
export function Panel({
  title,
  close,
  children,
}: {
  title: string;
  close: () => void;
  children: ReactNode;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    const el = ref.current!;
    el.showModal();
    return () => el.close();
  }, []);
  return (
    <dialog
      className="activityPanel"
      ref={ref}
      aria-label={title}
      onCancel={(e) => {
        e.preventDefault();
        e.stopPropagation();
        close();
      }}
    >
      <div className="row panelHead">
        <h2 className="grow">{title}</h2>
        <button autoFocus onClick={close}>
          关闭
        </button>
      </div>
      {children}
    </dialog>
  );
}
