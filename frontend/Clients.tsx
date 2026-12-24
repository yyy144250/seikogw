import { Dialog } from "./Panel";
// Clients.tsx：客户端接入页。为 Codex、Claude Code 等生成启动方式，并展示当前接入状态。
import { ProjectLaunch } from "./ProjectLaunch";
import { LauncherStatus } from "./LauncherStatus";
import { WorkBuddy } from "./WorkBuddy";
import { ClientAccounts } from "./ClientAccounts";
import { available, choicesFor } from "./clientCapabilities";
import { NativeModels } from "./NativeModels";
import { BuddyClient } from "./BuddyClient";
import { CodexApp } from "./CodexApp";
import { ModelPicker } from "./ModelPicker";
import { useState } from "react";
import { api } from "./desktop";
import { Switch } from "./common";
import type { DesktopUI } from "./useDesktop";
import { SquareTerminal, Code, Monitor } from "lucide-react";

export function Clients(ui: DesktopUI & { picker: React.ReactNode }) {
  const { state, running, run, copy, nav, busy, id, port } = ui;
  const [values, set] = useState<Record<string, string>>({});

  const [launch, autoLaunch] = useState(true);
  const [off, confirm] = useState("");
  const [profile, enable] = useState(false);
  const [size, resize] = useState("1024000");
  const protocols = state?.Protocols ?? [];
  const unified = running ? state?.Route === -3 : ui.directory.length > 0;
  const provider = unified ? -3 : running ? (state?.Route ?? 0) : id;
  const selected = ui.rows.find((p) => p.ID === provider);
  const choices = unified
    ? choicesFor(ui.directory, "responses")
    : provider === -1
      ? [...new Set(state?.Routes.map((r) => r.Alias))]
      : ui.selectable(provider);
  const fixed = running ? state?.Model : "";
  return (
    <>
      <article className="clientHub">
        <WorkBuddy ui={ui} />
        <WorkBuddy ui={ui} ide />
        {running && !state?.Active && (
          <button onClick={() => nav(3)}>转发已暂停 · 查看网关</button>
        )}
        {!running && !unified && (
          <div className="row clientHeader">
            <small className="grow">
              启用账号后自动同步模型。也可直接使用以下单一来源。
            </small>
            <button onClick={() => nav(1)}>管理供应商</button>
            {ui.picker}
          </div>
        )}
        {protocols.includes("responses") && (
          <CodexApp ui={ui} provider={provider} options={choices} />
        )}
        <div className="row clientSection">
          <b className="grow">终端启动器</b>
        </div>
        {available(
          state?.Launchers ?? [],
          ui.rows.length ? [...protocols, "messages"] : protocols,
        )
          .sort(
            (a, b) =>
              Number(!!state?.Clients[b.ID]) - Number(!!state?.Clients[a.ID]),
          )
          .map(({ ID: client, Name: name, Protocol }) => {
            const l = state?.Clients?.[client],
              codex = client === "codex";
            const pinned = ui.rows.find((p) => p.ID === l?.Provider);
            const supportsDefault = protocols.includes(Protocol);
            const key = provider + "/" + client;
            const model =
              l?.Model ||
              fixed ||
              (values[key] ?? (provider === id && ui.model ? ui.model : ""));
            const hy =
              codex &&
              ["hy4", "hy4-flash"].includes(model) &&
              selected?.URL.replace(/\/+$/, "") ===
                "https://tokenlink.woa.com/openapi/v1";
            function toggle() {
              if (busy) return;
              if (l) {
                confirm(client);
                return;
              }
              run(async () => {
                if (!model.trim()) throw new Error("请先选择模型");
                if (!running)
                  await (unified
                    ? api().StartUnified(Number(port))
                    : api().Start(provider, "", Number(port)));
                try {
                  if (hy && profile)
                    await api().ConnectProfile(model, Number(size));
                  else await api().Connect(client, model);
                } catch (e) {
                  if (!running) await api().Stop();
                  throw e;
                }
                if (launch) await api().OpenClient(client);
              }, name + " 启动器已配置");
            }
            return (
              <div key={client} className="agentBox">
                <div className="row">
                  {codex ? <SquareTerminal /> : <Code />}
                  <div className="grow">
                    <b>{name}</b>
                    <small>
                      {l?.Account
                        ? l.Paused
                          ? "账号停用 · 已暂停"
                          : (pinned?.Name ?? "独立线路") +
                            " · " +
                            (pinned?.Keys.find((k) => k.ID === l.Account)
                              ?.Name || "#" + l.Account)
                        : l
                          ? "已配置 · 仅新终端"
                          : supportsDefault
                            ? "未接入"
                            : "请单独指定 API 账号"}{" "}
                      · {Protocol}
                    </small>
                  </div>
                  {(supportsDefault || l) && (
                    <ModelPicker
                      directory={provider === -3 ? ui.directory : undefined}
                      native={codex ? ui : undefined}
                      sources={!running && !unified ? ui : undefined}
                      name={name}
                      value={!l && fixed ? "接入后 · " + fixed : model}
                      provider={
                        unified
                          ? "统一目录"
                          : state?.PlanID
                            ? "ChatGPT 订阅"
                            : (selected?.Name ?? "别名路由")
                      }
                      options={
                        unified ? choicesFor(ui.directory, Protocol) : choices
                      }
                      busy={busy}
                      error={ui.error}
                      locked={
                        !!l ||
                        !!fixed ||
                        (!selected?.Enabled && provider !== -1 && !unified)
                      }
                      refresh={
                        provider > 0
                          ? () => ui.refreshModels(provider)
                          : undefined
                      }
                      change={(m) => set({ ...values, [key]: m })}
                    />
                  )}
                  {l && (
                    <button
                      className="primary"
                      disabled={busy || (l.Account ? l.Paused : !state?.Active)}
                      onClick={() => run(() => api().OpenClient(client))}
                    >
                      {codex && unified && l.Revision ? "普通启动" : "选择目录启动"}
                    </button>
                  )}
                  {(supportsDefault || l) && (
                    <Switch label={name + " 接入"} on={!!l} toggle={toggle} />
                  )}
                </div>
                {l && <LauncherStatus entry={l} ui={ui} />}
                {codex && unified && l?.Revision && (
                  <ProjectLaunch key={l.Revision} ui={ui} revision={l.Revision} />
                )}
                {!l && ui.rows.length > 0 && (
                  <ClientAccounts ui={ui} client={client} launch={launch} />
                )}
                {codex &&
                  !state?.PlanID &&
                  (l ||
                    fixed ||
                    (!selected?.Enabled && provider !== -1 && !unified)) && (
                    <details>
                      <summary>使用 ChatGPT 订阅启动</summary>
                      <NativeModels ui={ui} />
                    </details>
                  )}
                <details>
                  <summary>启动设置与详情</summary>{" "}
                  <label className="launchOption">
                    <input
                      type="checkbox"
                      checked={launch}
                      onChange={(e) => autoLaunch(e.target.checked)}
                    />
                    接入后选择项目并打开终端
                  </label>
                  <p>
                    {Protocol} · 独立启动器只影响从这里新开的终端会话。转换为
                    Chat 时仅支持文本和函数工具。
                  </p>
                  {l && (
                    <button
                      onClick={() =>
                        run(() => copy(l.Command), "已复制启动命令")
                      }
                    >
                      复制命令
                    </button>
                  )}
                  {hy && !state?.Clients?.codex && (
                    <div className="profile">
                      <label>
                        <input
                          type="checkbox"
                          checked={profile}
                          onChange={(e) => enable(e.target.checked)}
                        />{" "}
                        使用混元独立模型目录（可选）
                      </label>
                      <p>
                        用于解决 Codex
                        缺少模型元数据的警告。仅影响这次独立启动，会替换模型基础指令，限定文本输入和
                        low 档推理。
                      </p>
                      {profile && (
                        <label>
                          上下文窗口（Token）{" "}
                          <input
                            type="number"
                            min={4096}
                            max={4000000}
                            value={size}
                            onChange={(e) => resize(e.target.value)}
                          />
                        </label>
                      )}
                    </div>
                  )}
                </details>
              </div>
            );
          })}
        {protocols.includes("chat") ? (
          <>
            <details>
              <summary className="clientSection">
                手动配置 CodeBuddy IDE
              </summary>
              <BuddyClient
                key={provider}
                ui={ui}
                provider={provider}
                options={unified ? choicesFor(ui.directory, "chat") : choices}
                ide
              />
            </details>
            <div className="row agentBox">
              <Monitor />
              <div className="grow">
                <b>Cursor 编辑器</b>
                <small>
                  在 Cursor 设置 → Models
                  中配置受支持的个人密钥。远端服务无法直连本机回环地址。
                </small>
              </div>
              <span>手动配置</span>
            </div>
          </>
        ) : (
          <p>
            仅开放流式 Responses。Codex
            工具集可能不兼容，其他本机工具请在网关设置复制连接信息。
          </p>
        )}{" "}
      </article>
      {off && (
        <Dialog title="断开客户端" busy={busy} close={() => confirm("")}>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              run(async () => {
                await api().Disconnect(off);
                confirm("");
              }, "已断开");
            }}
          >
            <h2>断开 {off === "codex" ? "Codex CLI" : "Claude Code"}？</h2>
            <p>移除本次启动器及其临时模型目录。之前复制的命令将失效。</p>
            <p>
              保留个人配置、MCP 和登录信息。
              {state?.Clients[off]?.Account
                ? "独立访问密钥会立即失效，已打开的终端也会断开。"
                : "网关继续运行，已打开的终端仍可访问网关。"}
            </p>
            <div className="row end">
              <button type="button" autoFocus disabled={busy} onClick={() => confirm("")}>
                取消
              </button>
              <button disabled={busy} style={{ color: "#bc3527" }}>
                确认断开
              </button>
            </div>
          </form>
        </Dialog>
      )}
    </>
  );
}
