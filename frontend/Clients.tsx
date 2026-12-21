import { useState } from "react";
import { api } from "./desktop";
import { Switch } from "./common";
import type { DesktopUI } from "./useDesktop";
import { SquareTerminal, Code, Monitor } from "lucide-react";

export function Clients(ui: DesktopUI & { picker: React.ReactNode }) {
  const { state, running, run, copy, nav, busy, id, port, picker, models } = ui;
  const [values, set] = useState<Record<string, string>>({});
  const [options, list] = useState<Record<number, string[]>>({});
  const [off, confirm] = useState("");
  const [profile, enable] = useState(false);
  const [size, resize] = useState("1024000");
  const provider = running ? (state?.Route ?? 0) : id;
  const selected = ui.rows.find((p) => p.ID === provider);
  const choices =
    provider === -1
      ? [...new Set(state?.Routes.map((r) => r.Alias))]
      : (options[provider] ?? (provider === id ? models : undefined) ?? []);
  const fixed = running ? state?.Model : "";
  return (
    <>
      <article>
        <div className="row">
          <h2 className="grow">{running ? "网关运行中" : "选择供应商"}</h2>
          {running ? (
            <small>
              {selected?.Name ?? "别名路由"} · {state?.Address}
            </small>
          ) : (
            picker
          )}
          {provider > 0 && (
            <button
              disabled={busy}
              onClick={() =>
                run(async () =>
                  list({
                    ...options,
                    [provider]: (await api().Models(provider)) ?? [],
                  }),
                )
              }
            >
              获取模型
            </button>
          )}
          <button onClick={() => nav(3)}>网关设置</button>
        </div>
        <p>
          {running
            ? "开启接入后，选择工作目录即可在终端启动。"
            : "开启任一客户端会同时启动本机网关，端口 " + port + "。"}{" "}
          厂商密钥保留在网关。
        </p>
        <datalist id="clientModels">
          {choices.map((m) => (
            <option key={m} value={m} />
          ))}
        </datalist>
      </article>
      <article>
        {["codex", "claude"].map((client) => {
          const l = state?.Clients?.[client],
            codex = client === "codex",
            name = codex ? "Codex CLI" : "Claude Code";
          const key = provider + "/" + client;
          const model =
            l?.Model ||
            fixed ||
            (values[key] ??
              (provider === id && ui.model ? ui.model : (choices[0] ?? "")));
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
              if (!running) await api().Start(provider, "", Number(port));
              try {
                if (hy && profile)
                  await api().ConnectProfile(model, Number(size));
                else await api().Connect(client, model);
              } catch (e) {
                if (!running) await api().Stop();
                throw e;
              }
            }, name + " 已接入，可选择项目启动");
          }
          return (
            <div key={client} className="agentBox">
              <div className="row">
                {codex ? <SquareTerminal /> : <Code />}
                <div className="grow">
                  <b>{name}</b>
                  <small>{l ? "已接入 · 可启动" : "未接入"}</small>
                </div>
                <input
                  style={{ width: "32%" }}
                  aria-label={name + " 模型"}
                  list="clientModels"
                  value={model}
                  placeholder="选择或输入模型"
                  disabled={!!l || !!fixed || busy}
                  onChange={(e) => set({ ...values, [key]: e.target.value })}
                />
                {l && (
                  <button
                    className="primary"
                    disabled={busy || !state?.Active}
                    onClick={() => run(() => api().OpenClient(client))}
                  >
                    选择项目启动
                  </button>
                )}
                <Switch label={name + " 接入"} on={!!l} toggle={toggle} />
              </div>
              <details>
                <summary>详情</summary>
                <p>
                  {codex ? "Responses" : "Messages"} ·
                  独立启动器只影响从这里新开的终端会话。转换为 Chat
                  时仅支持文本和函数工具。
                </p>
                {l && (
                  <button
                    onClick={() => run(() => copy(l.Command), "已复制启动命令")}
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
      </article>
      {off && (
        <div className="shade">
          <form
            role="dialog"
            aria-modal="true"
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
              保留个人配置、MCP
              和登录信息。网关继续运行，已打开的终端仍可访问网关。
            </p>
            <div className="row end">
              <button type="button" autoFocus onClick={() => confirm("")}>
                取消
              </button>
              <button disabled={busy} style={{ color: "#bc3527" }}>
                确认断开
              </button>
            </div>
          </form>
        </div>
      )}
    </>
  );
}
