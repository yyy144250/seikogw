// Only small UI values live here. No history rows, secrets, project paths,
// import/export payloads or dialogs should survive page switches.
export function visit(trail: number[], current: number, next: number) {
  if (current === next) return trail;
  // Following an explicit link to the previous page is equivalent to Back.
  if (trail.at(-1) === next) return trail.slice(0, -1);
  return [...trail.slice(-23), current];
}

export function backShortcut(
  event: Pick<
    KeyboardEvent,
    | "key"
    | "metaKey"
    | "ctrlKey"
    | "altKey"
    | "shiftKey"
    | "repeat"
    | "defaultPrevented"
    | "isComposing"
  >,
  blocked: boolean,
) {
  return (
    !blocked &&
    !event.repeat &&
    !event.defaultPrevented &&
    !event.isComposing &&
    event.metaKey &&
    !event.ctrlKey &&
    !event.shiftKey &&
    !event.altKey &&
    event.key === "["
  );
}

// Preserve an exact gateway history page on return, but never carry a
// watermark into a different query or let a manual refresh reuse stale rows.
export type Cursor = { scope: string; offset: number; snapshot: number };
export function resumeCursor(saved: Cursor | undefined, scope: string) {
  return saved &&
    saved.scope === scope &&
    saved.offset > 0 &&
    saved.snapshot > 0
    ? saved
    : { scope, offset: 0, snapshot: 0 };
}

// Prefer opening next to the trigger. When both sides are short use a
// vertically centered picker with a separately scrolling results list.
export function pickerBounds(
  anchor: Pick<DOMRect, "top" | "bottom" | "right">,
  width: number,
  height: number,
) {
  const margin = 12;
  const w = Math.max(0, Math.min(438, width - 2 * margin));
  const left = Math.max(margin, Math.min(width - w - margin, anchor.right - w));
  const above = anchor.top - margin - 6,
    below = height - anchor.bottom - margin - 6;
  const centered =
    Math.max(above, below) < 320 || anchor.bottom < 0 || anchor.top > height;
  const down = below >= Math.min(above, 420);
  const maxHeight = Math.max(
    0,
    Math.min(560, centered ? height - 2 * margin : down ? below : above),
  );
  return {
    width: w + "px",
    left: left + "px",
    maxHeight: maxHeight + "px",
    top: centered ? "50%" : down ? anchor.bottom + 6 + "px" : "auto",
    bottom: centered || down ? "auto" : height - anchor.top + 6 + "px",
    transform: centered ? "translateY(-50%)" : "none",
  };
}
