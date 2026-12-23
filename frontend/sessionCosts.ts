// sessionCosts.ts：按会话计算费用构成，区分已计价请求和无法估价的请求。
import type { Call } from "./history";
// 每次请求使用当时的线路价格。缺失报价不进入金额对比，仍参与 Token 排名。
export function sessionCosts(rows: Call[]) {
  const groups = new Map<
    string,
    {
      id: string; // 会话摘要
      count: number; // 已知用量的请求数
      input: number; // 输入 Token
      cached: number; // 缓存读取 Token
      repeat: number; // 重复工具调用次数
      cost: number; // 已计价费用
      priced: number; // 已计价次数
    }
  >();
  let delta = 0,
    comparable = 0;
  for (const r of rows) {
    if (!r.Known) continue;
    if (
      r.Priced &&
      r.Price?.Input > 0 &&
      r.Price.Cache >= 0 &&
      r.Cached <= r.Input
    ) {
      delta += (r.Cached * (r.Price.Input - r.Price.Cache)) / 1e6;
      comparable++;
    }
    if (!r.Session) continue;
    const g = groups.get(r.Session) ?? {
      id: r.Session,
      count: 0,
      input: 0,
      cached: 0,
      repeat: 0,
      cost: 0,
      priced: 0,
    };
    g.count++;
    g.input += r.Input;
    g.cached += r.Cached;
    g.repeat += r.Repeats || 0;
    if (r.Priced) {
      g.cost += r.Cost;
      g.priced++;
    }
    groups.set(r.Session, g);
  }
  return {
    delta,
    comparable,
    top: [...groups.values()]
      .sort((a, b) => b.input - b.cached - (a.input - a.cached))
      .slice(0, 5),
  };
}

export function taskReport(rows: Call[]) {
  const { delta, comparable } = sessionCosts(rows);
  const priced = rows.filter((r) => r.Priced && r.Known);
  const cost = priced.reduce((sum, r) => sum + r.Cost, 0);
  const money = (v: number) => "$" + v.toFixed(6);
  return [
    "任务 " + rows[0]?.Task.Name + " · 当前筛选范围",
    "请求 " +
      rows.length +
      " 次 · 已计价 " +
      priced.length +
      " 次 · 估算 " +
      (priced.length ? money(cost) : "未知"),
    "缓存对比 " +
      comparable +
      " 次 · " +
      (comparable
        ? (delta >= 0 ? "预计节省 " : "预计增加 ") + money(Math.abs(delta))
        : "缺少可比单价"),
    "以相同输入全部按普通输入单价计费为基准。只计最终响应，未计价部分不参与估算。",
  ].join("\n");
}
