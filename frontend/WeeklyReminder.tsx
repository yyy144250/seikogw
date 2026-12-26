import { CalendarDays, ChevronRight, X } from "lucide-react";
import { useState, useEffect } from "react";
import { api } from "./desktop";
import { selectView } from "./Explore";
import { weeklyFact } from "./projectWeekly";
import {
  showWeek,
  noticeWeek,
  mutedWeek,
  muteWeek,
  type WeeklyPreview,
} from "./weeklyNotice";

export function WeeklyReminder({
  day,
  refresh,
  open,
}: {
  day: number;
  refresh: number;
  open: () => void;
}) {
  const until = noticeWeek(day);
  const [muted, setMuted] = useState(mutedWeek);
  const [preview, show] = useState<WeeklyPreview>();
  // Today's polling changes the snapshot, not the completed week.
  useEffect(() => {
    if (until === muted) return;
    let live = true;
    api()
      .ProjectWeeklyPreview()
      .then(
        (p) => {
          if (live) show(p);
        },
        () => {
          if (live) show(undefined);
        },
      );
    return () => {
      live = false;
    };
  }, [until, muted, refresh]);
  if (!preview || !showWeek(preview, until, muted)) return null;
  return (
    <div className="weekReminder">
      <button
        className="bare"
        aria-label="查看上周项目周报"
        onClick={() => {
          selectView("projectTab", "项目周报");
          selectView("weeklyOffset", 0);
          open();
        }}
      >
        <CalendarDays />
        <span>
          <b>上周项目周报</b>{" "}
          <small>
            {preview.Active} 个活跃项目
            {preview.Count ? " · " + preview.Count + " 条提示" : ""}
          </small>
          <span>
            {preview.Fact
              ? preview.Label + " · " + weeklyFact(preview.Fact)
              : "查看各项目用量和每日变化"}
          </span>
        </span>
        <ChevronRight />
      </button>
      <button
        className="bare"
        aria-label="本周不再提醒"
        title="本周不再提醒"
        onClick={() => {
          muteWeek(until);
          setMuted(until);
        }}
      >
        <X />
      </button>
    </div>
  );
}
