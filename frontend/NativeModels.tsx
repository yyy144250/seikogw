// NativeModels.tsx：列出 Codex 原生订阅模型，并可在所选项目中直连启动，不经过网关。
import { QuotaHint } from "./QuotaHint";
import { SquareTerminal, RefreshCw } from "lucide-react";
import { api } from "./desktop";
import type { DesktopUI } from "./useDesktop";
import { identityLabel } from "./subscription";

export function NativeModels({
  ui,
  term = "",
  close,
}: {
  ui: DesktopUI;
  term?: string;
  close?: () => void;
}) {
  const s = ui.subscription;
  const logged = s?.Identity?.Type === "chatgpt";
  const models = (s?.Models ?? []).filter((m) =>
    (m.Model + " " + m.DisplayName).toLowerCase().includes(term.toLowerCase()),
  );
  return (
    <div className="nativeModels">
      <div className="row">
        <b className="grow">
          {s ? identityLabel(s, ui.masked) : "ChatGPT 订阅"}
        </b>
        <button
          disabled={ui.busy || ui.reading}
          onClick={ui.refreshSubscription}
        >
          <RefreshCw />
          {ui.reading ? "读取中…" : s ? "刷新" : "读取账号与模型"}
        </button>
      </div>
      <small>
        选择模型后选项目，在新终端启动 Codex CLI。使用本机 ChatGPT
        登录，不经过网关，不修改桌面端配置。
      </small>
      {s && <QuotaHint snapshot={s} />}
      {ui.accountError && <p role="alert">{ui.accountError}</p>}
      {s && !logged && <p>请先在 Codex 使用 ChatGPT 登录，再刷新。</p>}
      {logged && (
        <div className="results">
          {models.map((m) => (
            <button
              key={m.Model}
              disabled={ui.busy || ui.reading}
              onClick={() => {
                close?.();
                ui.run(async () => {
                  if (await api().OpenNativeCodex(m.Model))
                    ui.say("已请求启动原生 Codex CLI · " + m.Model);
                });
              }}
            >
              <SquareTerminal />
              <span>
                {m.DisplayName || m.Model}
                {m.IsDefault ? " · 默认" : ""}
              </span>
              <small>选择项目启动</small>
            </button>
          ))}
          {!models.length && (
            <p>
              {term
                ? "没有匹配的订阅模型"
                : "未取得模型目录，请刷新或在 Codex 中查看。"}
            </p>
          )}
        </div>
      )}
    </div>
  );
}
