// optimization.ts：从历史记录中找出可核对的优化线索，不直接给出节省金额承诺。
import type { Call } from "./history";

export function opportunities(rows: Call[]) {
  type Finding = {
    id: string; // 对应请求 ID
    type: string; // 线索类型
    value: number; // 用于比较哪条线索更突出
    message: string; // 给用户看的说明
  };
  const best = new Map<string, Finding>();
  function add(row: Call, type: string, value: number, message: string) {
    if (value > (best.get(type)?.value ?? 0))
      best.set(type, { id: row.ID, type, value, message });
  }
  const previous = new Map<string, Call>();
  for (const r of [...rows].sort((a, b) => a.At - b.At)) {
    if (r.RepeatedBytes > 0)
      add(
        r,
        "重复执行",
        r.RepeatedBytes,
        `相同参数和结果重复出现，共 ${r.RepeatedBytes.toLocaleString()} B。若文件未变化，可复用上次输出。`,
      );
    if (!r.Session || !r.Known || r.Status < 200 || r.Status >= 300) continue;
    // 只有同一供应商、账号、会话、任务和模型的相邻请求才比较输入增长和缓存下降。
    const key = JSON.stringify([
      r.Provider,
      r.AccountRef,
      r.Session,
      r.Task?.ID,
      r.Upstream || r.Model,
    ]);
    const p = previous.get(key);
    previous.set(key, r);
    if (!p) continue;
    const growth = r.Input - p.Input;
    if (growth >= 4096)
      add(
        r,
        "输入增长",
        growth,
        `相邻可见请求增加 ${growth.toLocaleString()} Token。先检查工具输出，尝试限定文件范围或只返回匹配行。`,
      );
    if (p.Input >= 4096 && r.Input >= 4096 && p.Cached > 0 && (r.Cached > 0 || r.CacheReported)) {
      const drop = p.Cached / p.Input - r.Cached / r.Input;
      if (drop >= 0.3)
        add(
          r,
          "缓存下降",
          drop,
          `缓存占比下降 ${(drop * 100).toFixed(1)} 个百分点。检查固定提示和工具定义的顺序是否变化。`,
        );
    }
  }
  return [...best.values()];
}
