// filters.ts：按时间范围筛选已经取出的用量记录，不会扩大后端读取窗口。
// 本地日期按日历计算，结束日期包含当天。滚动窗口则按实际小时数计算。
export function period(
  days: number,
  start: string,
  end: string,
  now = Date.now(),
) {
  let from = 0,
    until = Infinity;
  if (days > 0) from = now - days * 86400000; // 最近 N 天，按滚动小时计算
  if (days === -1) from = new Date(now).setHours(0, 0, 0, 0); // 今天从本地零点开始
  if (days === -2) { // 自定义起止日期，结束日包含当天
    if (start) from = new Date(start + "T00:00:00").getTime();
    if (end) until = new Date(end + "T00:00:00").setHours(24, 0, 0, 0);
  }
  return { from, until };
}
