import type { ReactNode } from "react";
import { ChevronDown, type LucideIcon } from "lucide-react";

type Props = {
  icon: LucideIcon;
  title: string;
  meta?: string;
  className?: string;
  onExpand?: (visible: boolean) => void;
  open?: boolean;
  children: ReactNode;
};

// Keep native keyboard interaction and mounted form state when collapsed.
export function Disclosure({
  icon: Icon,
  title,
  meta,
  open,
  children,
  className,
  onExpand,
}: Props) {
  return (
    <details
      className={className ? "disclosure " + className : "disclosure"}
      open={open}
      onToggle={onExpand ? (e) => onExpand(e.currentTarget.open) : undefined}
    >
      <summary>
        <Icon size={17} aria-hidden="true" />
        <span>{title}</span>
        {meta && <span className="disclosureMeta">{meta}</span>}
        <ChevronDown size={16} aria-hidden="true" />
      </summary>
      <div className="disclosureBody">{children}</div>
    </details>
  );
}
