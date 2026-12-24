import { useState } from "react";
export type Diff = {
  before: number;
  after: number;
  fixed: number;
  regressed: number;
  rows: { test: string; before: boolean; after: boolean }[];
};
export type Sample = { SHA256: string; Body: string; Files: string[] };
export type Example = {
  Patches: Record<string, Sample>;
  Task: {
    id: string;
    brief: string;
    base: string;
    editable: string[];
    protected: string[];
    environment: string;
  };
  Baseline: string;
  Diff: Diff;
};
import { scenario } from "./tasks";
export { scenario, taskName, patchName } from "./tasks";
export function Compare({
  diff: d,
  left,
  right,
}: {
  diff: Diff;
  left: string;
  right: string;
}) {
  const [all, setAll] = useState(false);
  const remaining = d.rows.filter((r) => !r.after).map((r) => scenario(r.test));
  const changed = d.fixed + d.regressed > 0;
  return (
    <>
      <div className="benchScores">
        {[left, right].map((title, i) => (
          <div key={i}>
            <span>{title}</span>
            <strong>
              {i ? d.after : d.before} <small>/ {d.rows.length} 项通过</small>
            </strong>
          </div>
        ))}
      </div>
      <div className="benchLine">
        <b>
          {changed
            ? "新增修复 " + d.fixed + " 项 · 回归 " + d.regressed + " 项"
            : "两份方案的检查结果一致"}
        </b>
        {changed && (
          <button aria-pressed={all} onClick={() => setAll(!all)}>
            {all ? "只看差异" : "显示全部检查"}
          </button>
        )}
      </div>
      {!!remaining.length && (
        <p className="miss">B 仍未通过 · {remaining.join("、")}</p>
      )}
      {d.rows
        .filter((r) => !changed || all || r.before !== r.after)
        .map((r) => (
          <details key={r.test} className="checkRow">
            <summary>
              <span>{scenario(r.test)}</span>
              {[r.before, r.after].map((ok, i) => (
                <span key={i} className={ok ? "pass" : "miss"}>
                  {i ? "B" : "A"} · {ok ? "通过" : "失败"}
                </span>
              ))}
            </summary>
            <code>{r.test}</code>
          </details>
        ))}
    </>
  );
}
