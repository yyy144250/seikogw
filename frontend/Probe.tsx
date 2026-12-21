import { useState } from "react";
import { api } from "./desktop";
export function Probe({ id, model }: { id: number; model: string }) {
  const [kind, select] = useState("Chat"),
    [busy, wait] = useState(false),
    [result, set] = useState("");
  async function test() {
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
      <select
        value={kind}
        disabled={busy}
        onChange={(e) => {
          select(e.target.value);
          set("");
        }}
      >
        {["Chat", "Responses", "Messages", "Chat SSE", "Chat Tools"].map(
          (k) => (
            <option key={k}>{k}</option>
          ),
        )}
      </select>
      <button disabled={busy} onClick={test}>
        {busy ? "测试中…" : "发送一次"}
      </button>
      <small role="status">{result}</small>
    </details>
  );
}
