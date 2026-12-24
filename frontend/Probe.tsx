// Probe.tsx：对当前模型发起一次能力测试。每次点击只测一个选项，会产生真实上游请求。
import { useState } from "react";
import { api } from "./desktop";
export const checks = [
  ["结构化提取", "从 4 笔订单筛选已付款项，严格核对 JSON 编号列表和总额。"],
  ["工具参数", "核对一次指定工具调用的名称、字段、类型和数值，不实际执行。"],
  ["上下文检索", "发送约 11 KB 合成文本，在 1,000 条记录中核对 3 个值。"],
  [
    "上下文检索 · 4 千条",
    "约 52 KB 合成文本，核对开头、中段和末尾的值。长输入可能增加费用。",
  ],
  [
    "上下文检索 · 16 千条",
    "约 208 KB 合成文本，核对开头、中段和末尾的值。输入费用较高，可能超出模型上下文窗口。",
  ],
];
export function Probe({ id, model }: { id: number; model: string }) {
  const [kind, select] = useState("Chat"),
    [busy, wait] = useState(false),
    [result, set] = useState("");
  const [results, record] = useState<Record<string, string>>({});
  async function test(kind: string, quality = false) {
    select(kind);
    wait(true);
    set("");
    try {
      const value = await api().Probe(id, model, kind);
      if (quality) record((old) => ({ ...old, [kind]: value }));
      else set(value);
    } catch (e) {
      if (quality) record((old) => ({ ...old, [kind]: String(e) }));
      else set(String(e));
    } finally {
      wait(false);
    }
  }
  return (
    <details>
      <summary>能力测试</summary>
      <p>
        每次向该供应商发送一个真实请求，可能计费。直接探测不经过任务预算，不执行工具。
      </p>
      <div className="sources">
        {["Chat", "Responses", "Messages", "Chat SSE", "Chat Tools"].map(
          (k) => (
            <button key={k} disabled={busy} onClick={() => test(k)}>
              {busy && kind === k ? "测试中…" : "测试 " + k}
            </button>
          ),
        )}
      </div>
      <small role="status">{result}</small>
      <h3>质量抽查 · Chat</h3>
      <p>
        每项单独发送 1 次请求，设置输出上限 128
        Token，可能计费。仅使用固定合成数据。协议不兼容、输出截断也会导致未通过，结果无法证明模型身份。
      </p>
      <small>
        结果可在「供应商健康 → 健康报告」查看。本机保留最近 500
        次抽查摘要，不保存提示词或回复。
      </small>
      {checks.map(([name, description]) => (
        <div key={name} className="row key">
          <div className="grow">
            <b>{name}</b>
            <small>{description}</small>
            <small role="status">
              {busy && kind === name ? "评测中…" : results[name] || "尚未评测"}
            </small>
          </div>
          <button disabled={busy} onClick={() => test(name, true)}>
            运行{name}
          </button>
        </div>
      ))}
    </details>
  );
}
