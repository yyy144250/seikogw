// OptimizationPanel.tsx：列出可验证的优化机会，例如重复工具输出或输入持续增长。
import { opportunities } from "./optimization";
import type { Call } from "./history";
export function OptimizationPanel({
  rows,
  open,
}: {
  rows: Call[];
  open: (id: string) => void;
}) {
  const items = opportunities(rows);
  if (!items.length) return null;
  return (
    <article>
      <h2>Token 优化建议</h2>
      {items.map((item) => (
        <div className="row key" key={item.type}>
          <div className="grow">
            <b>{item.type}</b>
            <p>{item.message}</p>
          </div>
          <button onClick={() => open(item.id)}>查看请求</button>
        </div>
      ))}
      <small>
        每类展示最明显的一次。输入增长 ≥ 4,096 Token，或两次输入均 ≥ 4,096
        且缓存占比下降 ≥ 30 个百分点时提示。建议不会自动修改请求。
      </small>
    </article>
  );
}
