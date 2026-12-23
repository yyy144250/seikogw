// Gateway.tsx：本地网关页。选择供应商或统一目录后启动、停止，并复制本次访问地址和密钥。
import { Disclosure } from "./Disclosure";
import { ModelPicker } from "./ModelPicker";
import { useState } from "react";
import { Server, KeyRound, ArrowRight, Copy, Play, Square } from "lucide-react";
import { api } from "./desktop";
import { Switch } from "./common";

import type { DesktopUI } from "./useDesktop";
export function Gateway({
  selectable,
  refreshModels,
  error,
  login,
  setLogin,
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
  | "login"
  | "setLogin"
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
  return (
    <>
      <article>
        <h2>
          桌面网关 · {status}
          {running && state?.ChatOnly ? " · 强制 Chat" : ""}
        </h2>
        {running && state ? (
          <>
            <p>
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
              　/　
              {state.Account > 0 && "密钥 #" + state.Account + " · "}
              {state.Model || "全部模型"}　/　{state.Active} 个可用上游
            </p>
            <div className="row">
              <code className="grow">{base}</code>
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
            <p>
              手动接入密钥随每次启动更新。停止网关或退出应用将断开正在进行的请求。
            </p>
            <button onClick={() => run(() => api().Stop(), "网关已停止")}>
              <Square />
              停止网关
            </button>
          </>
        ) : (
          <>
            <div className="row gatewayActions">
              <label>本机端口</label>
              <input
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
      <article>
        <h2>客户端配置</h2>
        <p>
          将客户端的 Base URL 和 API Key 指向本地网关。已运行的 CLI
          网关属于独立进程，请选择不同端口。
        </p>
        <button onClick={() => nav(5)}>
          查看客户端接入
          <ArrowRight />
        </button>
      </article>
    </>
  );
}
