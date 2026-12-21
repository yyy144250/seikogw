import { useEffect, useState } from "react";
import { Monitor, RefreshCw } from "lucide-react";
import { api } from "./desktop";
import type { DesktopUI } from "./useDesktop";
import { ModelPicker } from "./ModelPicker";

type Preview = Awaited<ReturnType<ReturnType<typeof api>["CodexPreview"]>>;
export function CodexApp({
  ui,
  provider,
  options,
}: {
  ui: DesktopUI;
  provider: number;
  options?: string[];
}) {
  const [preview, set] = useState<Preview>();
  const [draft, pick] = useState<{ id: number; model: string }>();
  const [confirm, ask] = useState(false);
  const [issue, fail] = useState("");
  const { state, run, busy, running, port } = ui;
  const selected = ui.rows.find((p) => p.ID === provider);
  const model = preview?.Connected
    ? preview.Model
    : (running && state?.Model) ||
      (draft?.id === provider
        ? draft.model
        : provider === ui.id
          ? ui.model
          : "");
  const connected = !!preview?.Connected;
  useEffect(() => {
    let active = true;
    api()
      .CodexPreview()
      .then((v) => {
        if (active) {
          set(v);
          fail("");
        }
      })
      .catch((e) => {
        if (active) fail(String(e));
      });
    return () => {
      active = false;
    };
  }, [running, state?.Address]);
  function apply() {
    if (!preview) return;
    const revision = preview.Revision;
    ask(false);
    run(async () => {
      if (!connected && !running) await api().Start(provider, "", Number(port));
      try {
        await api().SetCodexApp(connected ? "" : model, revision);
      } catch (e) {
        if (!connected && !running) await api().Stop();
        throw e;
      } finally {
        set(await api().CodexPreview());
      }
    }, "配置已更新，请完全退出并重开 Codex");
  }
  return (
    <div className="agentBox">
      <div className="row">
        <Monitor />
        <div className="grow">
          <b>Codex 桌面端</b>
          <small>
            {issue ||
              (!preview
                ? "检查配置中…"
                : !connected
                  ? "使用原配置 · Responses"
                  : preview.Conflict
                    ? "检测到外部更改 · 已保护配置"
                    : preview.Current
                      ? "已写入 · 重启 Codex 生效"
                      : "网关已变更 · 请断开后重新接入")}
          </small>
        </div>
        <button
          aria-label="重新检查配置"
          disabled={busy}
          onClick={() =>
            run(async () => {
              set(await api().CodexPreview());
              fail("");
            })
          }
        >
          <RefreshCw />
        </button>
        <ModelPicker
          name="Codex 桌面端"
          value={model}
          provider={selected?.Name ?? "别名路由"}
          options={options}
          busy={busy}
          error={ui.error}
          locked={
            connected ||
            !!(running && state?.Model) ||
            (!selected?.Enabled && provider !== -1)
          }
          refresh={provider > 0 ? () => ui.refreshModels(provider) : undefined}
          change={(model) => pick({ id: provider, model })}
        />
        <button
          disabled={busy || !preview || (!connected && !model)}
          onClick={() => ask(true)}
        >
          {connected ? "断开并还原" : "接入"}
        </button>
      </div>
      {confirm && preview && (
        <div className="shade">
          <form
            role="dialog"
            aria-modal="true"
            onSubmit={(e) => {
              e.preventDefault();
              apply();
            }}
          >
            <h2>{connected ? "还原 Codex 配置？" : "接入 Codex 桌面端？"}</h2>
            <p style={{ overflowWrap: "anywhere" }}>{preview.Path}</p>
            <p>
              {connected
                ? "只还原默认模型和供应商，移除 SeikoGW 配置。保留其他改动，遇到接入字段冲突时停止并保留备份。"
                : "先保存同目录备份 seikogw-backup.json，再设置默认模型和供应商。配置中仅写入本次网关访问令牌。"}{" "}
            </p>
            <b>
              {model} ·{" "}
              {connected
                ? preview.Address
                : state?.Address && running
                  ? state.Address
                  : "127.0.0.1:" + port}
            </b>
            <p>
              影响共享此配置的桌面端和 CLI。已有会话可能沿用旧模型，请新建会话核对模型。请完全退出并重开
              Codex。网关重启后需断开再接入。
            </p>
            <div className="row end">
              <button type="button" autoFocus onClick={() => ask(false)}>
                取消
              </button>
              <button className="primary" disabled={busy}>
                {connected
                  ? "确认还原"
                  : running
                    ? "确认接入"
                    : "启动网关并接入"}
              </button>
            </div>
          </form>
        </div>
      )}
    </div>
  );
}
