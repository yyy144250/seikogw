// 本地日期按日历计算，结束日期包含当天。滚动窗口则按实际小时数计算。
export function period(
  days: number,
  start: string,
  end: string,
  now = Date.now(),
) {
  let from = 0,
    until = Infinity;
  if (days > 0) from = now - days * 86400000;
  if (days === -1) from = new Date(now).setHours(0, 0, 0, 0);
  if (days === -2) {
    if (start) from = new Date(start + "T00:00:00").getTime();
    if (end) until = new Date(end + "T00:00:00").setHours(24, 0, 0, 0);
  }
  return { from, until };
}
