import { ArrowRight, Boxes, Monitor, Radio, RefreshCw } from "lucide-react";
import { setupHint } from "./homeFacts";
import { Page } from "./navigation";
import type { DesktopUI } from "./useDesktop";

// These hints only describe saved configuration. They cannot attest that a
// particular terminal has reloaded it or that an upstream call succeeded.
export function GettingStarted({
  ui,
  reload,
  busy,
}: {
  ui: DesktopUI;
  reload: () => void;
  busy: boolean;
}) {
  const { state, nav } = ui;
  const source = !!(ui.rows.length || ui.plans.length || ui.directory.length);
  const connected = !!(
    Object.keys(state?.Clients ?? {}).length ||
    state?.Managed?.length ||
    state?.LatestProject
  );
  const pendingCodex =
    state?.CodexBackupPresent && !state.Managed?.includes("codex-app");
  const hint = setupHint(source, connected, !!ui.running, pendingCodex);
  const steps = [
    {
      id: "source",
      icon: Boxes,
      label: "选择模型来源",
      note: source
        ? "已保存来源，可在供应商页核对授权和密钥。"
        : "沿用 Codex 登录可跳过这一步。也可以添加订阅或 API 密钥。",
      page: Page.providers,
      action: source ? "管理来源" : "添加来源",
    },
    {
      id: "client",
      icon: Monitor,
      label: "接入开发工具",
      note: pendingCodex
        ? "检测到 Codex 接入备份。若不再使用，可在接入页检查能否断开并还原。"
        : connected
          ? "检测到已有配置。如有改动，请按客户端提示重新打开。"
          : "在客户端接入页选择工具，预览后再写入配置。",
      page: Page.clients,
      action: connected || pendingCodex ? "查看接入" : "选择客户端",
    },
    {
      id: "gateway",
      icon: Radio,
      label: "查看第一次调用",
      note:
        pendingCodex && !connected
          ? "确认网关运行且接入已恢复后，从 Codex 发起一次请求。"
          : ui.running
            ? "在工具中正常发起一次请求。记录写入后，回到这里查看线路、结果与用量。"
            : "网关尚未启动。接入后确认网关在运行，再从工具发起请求。",
      page: Page.gateway,
      action: "检查网关",
    },
  ];
  return (
    <article className="startGuide">
      <div className="startLead">
        <h2>{hint.title}</h2>
        <p>{hint.note}</p>
      </div>
      <ol>
        {steps.map(({ id, icon: Icon, label, note, page, action }) => (
          <li key={id}>
            <Icon aria-hidden="true" />
            <div>
              <b>{label}</b>
              <small>{note}</small>
            </div>
            <button
              className={hint.next === id ? "primary" : undefined}
              onClick={() => nav(page)}
            >
              {action}
              {hint.next === id && <ArrowRight />}
            </button>
          </li>
        ))}
      </ol>
      <div className="row">
        <small className="grow">本机还没有网关记录。刷新只读取本地数据。</small>
        <button className="bare" onClick={reload} disabled={busy}>
          <RefreshCw className={busy ? "spin" : ""} />
          刷新记录
        </button>
      </div>
    </article>
  );
}
