// Gateway.tsx：本地网关页。选择供应商或统一目录后启动、停止，并复制本次访问地址和密钥。
import { Disclosure } from "./Disclosure";
import { ModelPicker } from "./ModelPicker";
import { useEffect, useRef, useState } from "react";
import { Dialog } from "./Panel";
import { stopImpact } from "./gatewayStop";
import { Server, KeyRound, ArrowRight, Copy, Play, Square } from "lucide-react";
import { api } from "./desktop";
import "./styles/gateway.css";

import type { DesktopUI } from "./useDesktop";
export function Gateway({
  selectable,
  refreshModels,
  error,
  state,
  busy,
  id,
  port,
  listen,
  model,
  route,
  rows,
  current,
  running,
  selected,
  base,
  run,
  nav,
  copy,
  status,
  picker,
  empty,
}: Pick<
  DesktopUI,
  | "selectable"
  | "refreshModels"
  | "error"
  | "state"
  | "busy"
  | "id"
  | "port"
  | "listen"
  | "model"
  | "route"
  | "rows"
  | "current"
  | "running"
  | "selected"
  | "base"
  | "run"
  | "nav"
  | "copy"
  | "status"
> & { picker: React.ReactNode; empty: React.ReactNode }) {
  const [chatID, only] = useState<number>();
  const configured = state?.Managed?.includes("codex-app");
  const pendingCodex = state?.CodexBackupPresent && !configured;
  return (
    <div className="gatewayWorkspace">
      <article>
        <div className="row gatewayStatus">
          <h2>
            <Server /> 桌面网关
          </h2>
          <span className="grow">
            <em className={running ? "green" : ""} />
            {status}
          </span>
          {running && state && (
            <StopGateway state={state} busy={busy} run={run} />
          )}
        </div>
        {running && state ? (
          <>
            <div className="gatewayFacts">
              <div>
                <small>转发方式</small>
                {state.Route === -3
                  ? "统一网关"
                  : state.PlanID
                    ? "ChatGPT 订阅 · " + state.PlanID.slice(0, 8)
                    : state.Route === -1
                      ? "别名路由 · " +
                        (state.Strategy === "cost"
                          ? "低价优先"
                          : state.Strategy === "speed"
                            ? "速度优先"
                            : "加权轮询")
                      : selected?.Name || "已移除"}
                {state.Account > 0 && " · 密钥 #" + state.Account}
                {state.ChatOnly && " · 强制 Chat"}
              </div>
              <div>
                <small>模型范围</small>
                {state.Model || "不限单一模型"}
              </div>
              <div>
                <small>{state.Route === -3 ? "可用线路" : "可用上游"}</small>
                {state.Active} 个
                {state.Active === 0 ? (
                  <small>
                    {state.Route === -3
                      ? pendingCodex
                        ? "暂无线路，请先核对 Codex 接入"
                        : "暂无线路，可在客户端接入中配置 Codex 登录"
                      : "已暂停转发"}
                  </small>
                ) : state.Route === -3 && configured ? (
                  <small>启用 Codex 登录时，该入口也计入线路数</small>
                ) : null}
              </div>
            </div>
            <div className="row gatewayAddress">
              <div className="grow">
                <small>手动接入 · Base URL</small>
                <code>{base}</code>
              </div>
              <button onClick={() => run(() => copy(base), "地址已复制")}>
                <Copy />
                复制地址
              </button>
              <button
                onClick={() =>
                  run(
                    async () => copy(await api().AccessKey()),
                    "本次网关密钥已复制",
                  )
                }
              >
                <KeyRound />
                复制访问密钥
              </button>
            </div>
            {state.PlanID && (
              <p>
                本机工具可填写上方 Base URL 和访问密钥，模型填 {state.Model}
                。支持流式 Responses 和 Chat Completions。请发送完整历史，Chat
                请勿设置输出上限。
              </p>
            )}
            <small>
              手动接入密钥每次启动时更新。退出应用或停止网关可能中断请求。
            </small>
          </>
        ) : (
          <>
            <div className="row gatewayActions">
              <label htmlFor="gatewayPort">本机端口</label>
              <input
                id="gatewayPort"
                type="number"
                value={port}
                onChange={(e) => listen(e.target.value)}
              />
              <button
                className="primary"
                disabled={busy}
                onClick={() =>
                  run(() => api().StartUnified(Number(port)), "统一网关已启动")
                }
              >
                启动统一网关
              </button>
            </div>
            <small>
              仅监听 127.0.0.1。若 CLI 网关也在运行，请使用不同端口。
            </small>
            <Disclosure icon={Server} title="单供应商模式">
              {rows.length ? (
                <>
                  <p>
                    仅监听 127.0.0.1。选择一家供应商，启用的密钥会参与轮询。
                  </p>
                  <div className="fields">
                    供应商{picker}模型范围
                    <div className="row scope">
                      <ModelPicker
                        key={id}
                        name="本地网关"
                        provider={current?.Name ?? ""}
                        value={model}
                        options={selectable(id)}
                        refresh={() => refreshModels(id)}
                        busy={busy}
                        locked={!current?.Enabled}
                        change={route}
                        error={error}
                      />
                      {model ? (
                        <button disabled={busy} onClick={() => route("")}>
                          取消限定
                        </button>
                      ) : (
                        <small>当前允许所有模型</small>
                      )}
                    </div>
                    本机端口
                    <input
                      type="number"
                      aria-label="本机端口"
                      value={port}
                      onChange={(e) => listen(e.target.value)}
                    />
                    协议转换
                    <label className="gatewayChat">
                      <input
                        type="checkbox"
                        checked={chatID === id}
                        onChange={(e) =>
                          only(e.target.checked ? id : undefined)
                        }
                      />
                      <span>
                        仅使用 Chat Completions
                        <small>
                          将 Responses 和 Messages 转为
                          Chat，仅支持文本和函数工具。
                        </small>
                      </span>
                    </label>
                  </div>
                  <div className="row gatewayActions">
                    <button
                      className="primary"
                      disabled={!current?.Enabled || busy}
                      onClick={() =>
                        run(
                          () =>
                            chatID === id
                              ? api().StartChat(id, model, Number(port))
                              : api().Start(id, model, Number(port)),
                          "网关已启动",
                        )
                      }
                    >
                      <Play />
                      启动网关
                    </button>
                  </div>
                </>
              ) : (
                empty
              )}
            </Disclosure>
          </>
        )}
      </article>
      <article className="row gatewayClients">
        <div className="grow">
          <h2>客户端接入</h2>
          <small>
            {configured
              ? "已登记 Codex 桌面端。可在接入页核对最近一次请求和已有对话的接入状态。"
              : pendingCodex
                ? "检测到 Codex 接入备份。请到接入页核对原端口，按提示恢复接入或断开并还原。"
                : "使用 Codex 登录时，请在接入页配置专用入口，无需手动粘贴地址或密钥。"}
          </small>
          <details>
            <summary>旧对话提示 404 怎么办？</summary>
            <small>
              先保存任务，检查「Codex 桌面端」是否包含已有的 OpenAI
              对话。如果显示「恢复接入」，先恢复。完全退出并重开
              Codex，让旧对话重新读取配置。
            </small>
          </details>
        </div>
        <button onClick={() => nav(5)}>
          查看接入 <ArrowRight />
        </button>
      </article>
    </div>
  );
}

function StopGateway({
  state,
  busy,
  run,
}: Pick<DesktopUI, "busy" | "run"> & {
  state: NonNullable<DesktopUI["state"]>;
}) {
  const [open, show] = useState(false);
  const [live, setLive] = useState<{ Total: number } | null>();
  const stopping = useRef(false);
  useEffect(() => {
    if (!open) return;
    let active = true;
    // 实时状态只是辅助信息，读取延迟时仍允许用户决定是否停止。
    const fallback = window.setTimeout(() => setLive(null), 2000);
    async function read() {
      try {
        const { Total } = await api().LiveRequests();
        if (active) setLive({ Total });
      } catch {
        if (active) setLive(null);
      } finally {
        window.clearTimeout(fallback);
      }
    }
    void read();
    return () => {
      active = false;
      window.clearTimeout(fallback);
    };
  }, [open]);

  function close() {
    if (stopping.current) return;
    show(false);
    setLive(undefined);
  }
  async function stop() {
    if (busy || stopping.current || live === undefined) return;
    stopping.current = true;
    try {
      await run(() => api().StopWithReport(), "网关已停止");
    } finally {
      stopping.current = false;
      close();
    }
  }
  const impact = stopImpact(state, live ?? null);
  return (
    <>
      <button disabled={busy} onClick={() => show(true)}>
        <Square />
        停止网关
      </button>
      {open && (
        <Dialog title="停止网关" busy={busy} close={close}>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              void stop();
            }}
          >
            <h2>停止本机网关？</h2>
            <p role="status">
              {live === undefined ? "正在检查请求…" : impact.requests}
              未完成的请求可能中断，本次访问密钥和临时启动命令会失效。
            </p>
            {impact.effects.map((effect) => (
              <small key={effect}>{effect}</small>
            ))}
            <p>保留供应商配置和已写入的用量记录。</p>
            <div className="row end">
              <button
                type="button"
                data-initial-focus="true"
                disabled={busy}
                onClick={close}
              >
                取消
              </button>
              <button
                type="submit"
                disabled={busy || live === undefined}
                className="primary"
              >
                {busy ? "正在停止…" : "确认停止"}
              </button>
            </div>
          </form>
        </Dialog>
      )}
    </>
  );
}
