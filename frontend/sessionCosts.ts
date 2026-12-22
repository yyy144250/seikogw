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
