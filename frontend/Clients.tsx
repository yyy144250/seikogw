import { useState } from "react";
import { SquareTerminal, Cable } from "lucide-react";
import { api } from "./desktop";
import type { DesktopUI } from "./useDesktop";
export function Clients({
  agentModel,
  pickModel,
  state,
  running,
  run,
  nav,
  copy,
}: Pick<
  DesktopUI,
  "agentModel" | "pickModel" | "state" | "running" | "run" | "nav" | "copy"
>) {
  const model = state?.Model && running ? state.Model : agentModel;
  const [profile, enable] = useState(false);
  const [size, resize] = useState("1024000");
  const hy =
    ["hy4", "hy4-flash"].includes(model) &&
    state?.Providers.some(
      (p) =>
        p.ID === state.Route &&
        p.URL.replace(/\/+$/, "") === "https://tokenlink.woa.com/openapi/v1",
    );
  return (
    <>
      {" "}
      <article>
        <h2>独立启动器</h2>
        <p>
          Codex 使用 Responses，Claude Code 使用 Messages。转到 Chat
          时仅支持完整文本历史和函数工具，网页搜索等可选工具可能被省略。
        </p>
        <p>
          先启动本地网关。选择模型后生成仅本次网关有效的启动命令，在项目终端粘贴运行。原客户端配置保持不变。断开只影响新启动，已运行的会话请自行退出。
        </p>
        <input
          style={{ width: "100%" }}
          placeholder="模型 ID 或已保存的路由别名"
          value={state?.Model && running ? state.Model : agentModel}
          disabled={!!(state?.Model && running)}
          onChange={(e) => pickModel(e.target.value)}
        />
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
        {["codex", "claude"].map((client) => {
          const l = state?.Clients?.[client];
          return (
            <div className="row key" key={client}>
              <b>{client === "codex" ? "Codex" : "Claude Code"}</b>
              <small className="grow">{l?.Model || "未接入"}</small>
              {l ? (
                <>
                  <button
                    onClick={() =>
                      run(() => copy(l.Command), "已复制，粘贴到项目终端运行")
                    }
                  >
                    复制启动命令
                  </button>
                  <button
                    onClick={() =>
                      run(() => api().Disconnect(client), "已解除接入")
                    }
                  >
                    断开并还原
                  </button>
                </>
              ) : (
                <button
                  disabled={!running}
                  onClick={() =>
                    run(
                      () =>
                        client === "codex" && profile && hy
                          ? api().ConnectProfile(model, Number(size))
                          : api().Connect(client, model),
                      "已生成独立启动器",
                    )
                  }
                >
                  接入
                </button>
              )}
            </div>
          );
        })}
      </article>
      <article>
        <h2>将客户端接入 SeikoGW</h2>
        <p>
          1　添加供应商，在展开的卡片中保存密钥。Ollama 等免密服务可跳过密钥。
        </p>
        <p>
          2　在模型库中获取模型，再选择用于网关。也可以直接到本地网关填写模型
          ID。
        </p>
        <p>
          3　启动网关，复制地址和本次访问密钥，填入支持自定义地址的客户端。Codex
          优先使用原生 Responses。
        </p>
        <button onClick={() => nav(3)}>
          <Cable />
          前往本地网关
        </button>
      </article>
      <article>
        <h2>
          <SquareTerminal /> 对照命令行
        </h2>
        <p>
          在项目根目录执行以下命令，查看第 17～19 课使用的同一份数据。把 1
          换成实际供应商编号。
        </p>
        <pre>
          {
            "go run ./cmd/seikogw provider list\ngo run ./cmd/seikogw key list 1\ngo run ./cmd/seikogw models 1"
          }
        </pre>
        <p>
          从 CLI 修改配置后，点击右上角刷新。若独立 CLI
          网关也在运行，仍需单独向它发送 SIGHUP。
        </p>
      </article>
    </>
  );
}
