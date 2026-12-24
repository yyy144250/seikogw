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
export const taskName = (id: string) =>
  id === "stream-format" ? "流式响应 502" : "推理档位丢失";
export const patchName = (id: string) =>
  ({ partial: "仅兼容大小写", hardcoded: "写死 high", fixed: "完整修复" })[
    id
  ] ?? id;
const scenarios: Record<string, string> = {
  native: "原生 Responses 保留参数",
  auth: "401 鉴权失败时不回退",
  "TEXT/Event-Stream;_charset=UTF-8": "兼容大小写与字符集",
  "application/json": "识别误标为 JSON 的流",
  "#00": "识别缺失类型的流",
  "text/plain": "长流式响应保持完整",
  "text/html网页": "识别网页错误",
  "application/json参数": "返回参数错误 400",
  "application/json额度": "返回额度错误 429",
  "application/jsonJSON": "拒绝非流式 JSON",
  "text/plain格式异常": "拒绝损坏的流",
  为空: "识别空响应",
  absent: "未指定时不补默认值",
  summary: "仅有摘要时保留空档位",
  null: "空值不补档位",
  number: "拒绝数字档位",
  blank: "拒绝空白档位",
  malformed: "拒绝错误结构",
};
export function scenario(test: string) {
  const name = test.slice(test.indexOf("/") + 1);
  const match = name.match(/^(405|501)-(.+)$/);
  return match
    ? match[1] + " 回退 · " + (scenarios[match[2]] ?? "保留 " + match[2])
    : (scenarios[name] ?? name);
}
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
