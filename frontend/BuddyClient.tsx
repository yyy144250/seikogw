// BuddyClient.tsx：展示 WorkBuddy / CodeBuddy 的接入入口和当前状态。
import { useState } from "react";
import work from "@lobehub/icons-static-svg/icons/workbuddy-color.svg";
import code from "@lobehub/icons-static-svg/icons/codebuddy-color.svg";
import { api } from "./desktop";
import { ModelPicker } from "./ModelPicker";
import type { DesktopUI } from "./useDesktop";

export function BuddyClient({
  ui,
  provider,
  options,
  ide,
}: {
  ui: DesktopUI;
  provider: number;
  options?: string[];
  ide: boolean;
}) {
  const { running, state, run, busy, copy, base, port } = ui;
  const name = ide ? "CodeBuddy IDE" : "WorkBuddy";
  const selected = ui.rows.find((p) => p.ID === provider);
  const [draft, pick] = useState("");
  const [open, show] = useState(false);
  const fixed = running ? state?.Model : "";
  const model = fixed || draft || (provider === ui.id ? ui.model : "");
  const locked =
    !state?.PlanID && provider !== -3 && provider !== -1 && !selected?.Enabled;
  const url = base + "/chat/completions";
  async function copyAccess(config: boolean) {
    const apiKey = await api().AccessKey();
    if (!apiKey) throw new Error("请先启动网关");
    await copy(
      config
        ? JSON.stringify(
            {
              id: model,
              name: "SeikoGW · " + model,
              vendor: "SeikoGW",
              url,
              apiKey,
            },
            null,
            2,
          )
        : apiKey,
    );
  }
  return (
    <div className="agentBox">
      <div className="row">
        <img alt="" src={ide ? code : work} />
        <div className="grow">
          <b>{name}</b>
          <small>OpenAI Chat · 手动配置</small>
        </div>
        <ModelPicker
          directory={provider === -3 ? ui.directory : undefined}
          name={name}
          value={fixed ? "待配置 · " + model : model}
          provider={
            provider === -3
              ? "统一目录"
              : state?.PlanID
                ? "ChatGPT 订阅"
                : (selected?.Name ?? "别名路由")
          }
          options={options}
          busy={busy}
          error={ui.error}
          locked={locked || !!fixed}
          refresh={provider > 0 ? () => ui.refreshModels(provider) : undefined}
          change={pick}
        />
        <button
          disabled={busy || locked || !model}
          onClick={() => {
            if (running) {
              show(!open);
              return;
            }
            run(async () => {
              await (provider === -3
                ? api().StartUnified(Number(port))
                : api().Start(provider, "", Number(port)));
              show(true);
            }, "网关已启动");
          }}
        >
          {!running ? "启动并配置" : open ? "收起" : "查看配置"}
        </button>
      </div>
      {running && open && model && (
        <>
          <p>
            {ide
              ? "将模型对象添加到 ~/.codebuddy/models.json 的 models 数组，已有相同 ID 时请先核对。"
              : "设置 → 模型 → 自定义 API，选择 OpenAI Chat，开启自定义协议并填写完整 URL。"}
          </p>
          <div className="row">
            <code className="grow">{url}</code>
            <button onClick={() => run(() => copy(url), "地址已复制")}>
              复制 URL
            </button>
            <button onClick={() => run(() => copy(model), "模型已复制")}>
              复制模型 ID
            </button>
          </div>
          <div className="row">
            <button
              disabled={busy}
              onClick={() => run(() => copyAccess(false), "网关密钥已复制")}
            >
              复制 API Key
            </button>
            {ide && (
              <button
                disabled={busy}
                onClick={() => run(() => copyAccess(true), "模型对象已复制")}
              >
                复制模型 JSON（含密钥）
              </button>
            )}
          </div>
          <small>
            仅供本机使用。保存后选择该模型，新建对话验证。网关重启后请更新密钥，断开时切回原模型。
          </small>
        </>
      )}
    </div>
  );
}
