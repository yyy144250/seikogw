export type WeeklyPreview = {
  Until: number;
  Active: number;
  Count: number;
  Label: string;
  Fact: string;
};

// Monday is also the exclusive end of the last closed week. Keep only
// this boundary in preferences, never a project identity or report.
export function noticeWeek(day: number) {
  const time = new Date(day);
  time.setHours(0, 0, 0, 0);
  time.setDate(time.getDate() - ((time.getDay() + 6) % 7));
  return time.getTime();
}
export function reportBoundary(now: number, rolling: boolean) {
  return rolling ? new Date(now).setHours(0,0,0,0) : noticeWeek(now);
}
export function showWeek(
  p: WeeklyPreview | undefined,
  until: number,
  muted: number,
) {
  return !!p && p.Active > 0 && until === p.Until && until !== muted;
}
const key = "seiko.projectWeekly.mutedUntil";
let current = 0;
export function mutedWeek() {
  if (current) return current;
  try {
    return Number(localStorage.getItem(key)) || current;
  } catch {
    return current;
  }
}
export function muteWeek(until: number) {
  current = until;
  try {
    localStorage.setItem(key, String(until));
  } catch {
    /* This session still remembers the choice. */
  }
}
