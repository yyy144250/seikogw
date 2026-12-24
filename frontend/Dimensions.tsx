import { projectKey } from "./projectIdentity";
import { useState } from "react";
import type { Call } from "./history";
import { summarize, performanceSummary } from "./usageStats";
const labels = { Client: "客户端", AccountRef: "账号", Project: "项目" };
type Field = keyof typeof labels;
export function Dimensions({
  rows,
  open,
}: {
  rows: Call[];
  open: (field: Field, key: string) => void;
}) {
  const [field, set] = useState<Field>("Client");
  const map = new Map<string, Call[]>();
  for (const r of rows) {
    const id = field === "Project" ? projectKey(r) : r[field] || "";
    if (!map.has(id)) map.set(id, []);
    map.get(id)!.push(r);
  }
  return (
    <article className="insights">
      <div className="sources">
        {(Object.keys(labels) as Field[]).map((k) => (
          <button key={k} aria-pressed={field === k} onClick={() => set(k)}>
            {labels[k]}
          </button>
        ))}
      </div>
      <small>
        账号按最终尝试归属。共享入口、未关联项目或旧记录可能无法识别。
      </small>
      {[...map]
        .sort((a, b) => b[1].length - a[1].length)
        .map(([id, list]) => {
          const s = summarize(list);
          return (
            <div key={id} className="row key">
              <button
                className="grow"
                title={id}
                onClick={() => open(field, id)}
              >
                {(field === "AccountRef" && !id.includes("/")
                  ? id.slice(0, 8)
                  : id) || "未识别"}
              </button>
              <span>
                成功 {performanceSummary(list).success}/{list.length}
              </span>
              <span>
                {s.known
                  ? (s.input + s.output).toLocaleString() + " Token"
                  : "用量未知"}
              </span>
              <span>{s.priced ? "$" + s.cost.toFixed(6) : "未计价"}</span>
            </div>
          );
        })}
    </article>
  );
}
