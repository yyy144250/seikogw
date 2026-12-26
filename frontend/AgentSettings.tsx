import { useEffect, useState } from "react";
import { Cable, Copy } from "lucide-react";
import { api } from "./desktop";
import {
  type Access,
  configText,
  connection,
  connectionHint,
  questions,
} from "./agentAccess";
import "./styles/agentAccess.css";

// One settings page may sit beneath the AI analysis dialog. Invalidate
// pending reads in both views immediately after a permission change.
const changes = new EventTarget();

export default function AgentAccess() {
  const [view, set] = useState<Access>();
  const [busy, lock] = useState(false);
  const [client, choose] = useState<"Codex" | "Claude Code">("Codex");
  const [notice, say] = useState("");
  const [revision, changed] = useState(0);
  useEffect(() => {
    const update = () => {
      say("");
      changed((n) => n + 1);
    };
    changes.addEventListener("change", update);
    return () => changes.removeEventListener("change", update);
  }, []);
  useEffect(() => {
    if (busy) return;
    let alive = true;
    let timer: number;
    async function refresh() {
      try {
        const v = await api().AgentAccess();
        if (!alive) return;
        set(v);
        if (v.Enabled) timer = window.setTimeout(refresh, 3000);
      } catch {
        if (alive) {
          set(undefined);
          say("无法读取授权状态，请重新打开此页。");
        }
      }
    }
    refresh();
    return () => {
      alive = false;
      window.clearTimeout(timer);
    };
  }, [busy, revision]);
  const copy = async (text: string, label: string) => {
    try {
      await window.runtime.ClipboardSetText(text);
      say("已复制" + label + "。");
    } catch {
      say("复制失败，请手动选取。");
    }
  };
  if (!view) return <p role="status">{notice || "正在读取本机授权…"}</p>;
  const change = async (enabled: boolean, amounts: boolean) => {
    lock(true);
    say("");
    try {
      const v =
        enabled && view.Enabled
          ? await api().SetAgentAmounts(amounts)
          : await api().SetAgentAccess(enabled, false);
      changes.dispatchEvent(new Event("change"));
      set(v);
      say(
        enabled
          ? "请在客户端连接或重新连接 SeikoGW。"
          : "已停止共享，旧连接失效。",
      );
    } catch {
      changes.dispatchEvent(new Event("change"));
      try {
        set(await api().AgentAccess());
      } catch {
        set(undefined);
      }
      say("授权变更未完成。请检查是否打开了另一份应用，并核对当前状态。");
    } finally {
      lock(false);
    }
  };
  const text = configText(view, client);
  return (
    <div className="agentAccess">
      <article>
        <div className="row">
          <Cable aria-hidden="true" />
          <h2 className="grow">Agent 数据 · MCP</h2>
          <button
            className={view.Enabled ? "" : "primary"}
            disabled={busy}
            onClick={() => change(!view.Enabled, false)}
          >
            {view.Enabled ? "停止共享并撤销" : "开启只读共享"}
          </button>
        </div>
        <p>
          允许本机同一系统用户下的客户端读取今日出口用量、今日前五会话的当日与跨天统计、上下文各部分的字节数与相邻请求增减、工具交接和优化建议，以及近
          24 小时最近 12 次失败和后续进展。
        </p>
        <p>
          报告不含会话名、模型名、原始编号、对话正文、工具名和参数、路径和密钥。客户端可能把摘要发给模型。退出应用会撤销授权，关闭窗口仍会共享。
        </p>
        <div className="row">
          <span className="grow">
            {view.Enabled ? "已开启" : "未开启"} ·{" "}
            {view.Amounts ? "含已计价估算" : "不含金额"}
          </span>
          <label>
            <input
              type="checkbox"
              disabled={!view.Enabled || busy}
              checked={view.Amounts}
              onChange={(e) => change(true, e.currentTarget.checked)}
            />
            共享估算金额
          </label>
        </div>
        {view.Enabled && (
          <div className="agentActivity">
            <strong>{connection(view)}</strong>
            {connectionHint(view) && <p>{connectionHint(view)}</p>}
          </div>
        )}
        <small>
          变更金额权限会断开连接并清空计数。撤销无法收回已发送的摘要。
        </small>
      </article>
      <article>
        <div className="row">
          <div
            className="sources segments"
            role="group"
            aria-label="客户端配置"
          >
            {(["Codex", "Claude Code"] as const).map((name) => (
              <button
                key={name}
                aria-pressed={name === client}
                onClick={() => {
                  choose(name);
                  say("");
                }}
              >
                {name}
              </button>
            ))}
          </div>
          <span className="grow" />
          <button disabled={!text} onClick={() => copy(text, client + " 配置")}>
            <Copy />
            复制配置
          </button>
        </div>
        <p>
          {client === "Codex"
            ? "合并到 ~/.codex/config.toml，已有同名区块时请更新。"
            : "在项目 .mcp.json 的 mcpServers 中合并 seikogw 项，保留其他服务。请勿提交本机路径。"}{" "}
          保持应用运行，在客户端重新加载 MCP。此处只复制，不改文件。
        </p>
        <pre tabIndex={0} aria-label={client + " 本机配置"}>
          {text || "无法确定应用位置，请从应用程序目录重新启动。"}
        </pre>
      </article>
      <div role="status">{notice}</div>
      <details className="agentExamples">
        <summary>在已有对话中提问 · {questions.length} 个示例</summary>
        {questions.map((q) => (
          <div className="row" key={q}>
            <p className="grow">{q}</p>
            <button onClick={() => copy(q, "示例问题")}>复制问题</button>
          </div>
        ))}
      </details>
    </div>
  );
}
