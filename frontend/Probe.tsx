// Probe.tsx：对当前模型发起一次能力测试。每次点击只测一个选项，会产生真实上游请求。
import { useState } from "react";
import { api } from "./desktop";
export function Probe({ id, model }: { id: number; model: string }) {
  const [kind, select] = useState("Chat"),
    [busy, wait] = useState(false),
    [result, set] = useState("");
  async function test(kind: string) {
    select(kind);
    wait(true);
    set("");
    try {
      set(await api().Probe(id, model, kind));
    } catch (e) {
      set(String(e));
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
    </details>
  );
}
