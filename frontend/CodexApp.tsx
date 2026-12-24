import { Dialog } from "./Panel";
// CodexApp.tsx：预览、接入、还原 Codex 桌面端配置，并显示最近一次网关请求结果。
import { identityLabel } from "./subscription";
import { RestartCodex } from "./RestartCodex";
import { useEffect, useRef, useState } from "react";
import { Monitor, RefreshCw } from "lucide-react";
import { api } from "./desktop";
import type { DesktopUI } from "./useDesktop";
import { DirectoryPicker } from "./DirectoryPicker";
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
  const [menu, setMenu] = useState<string[]>([]);
  const [draft, pick] = useState<{ id: number; model: string }>();
  const [confirm, ask] = useState(false);
  const [restored, markRestored] = useState(false);
  const [resume, reconnect] = useState(false);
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
  const last = preview?.Last;
  const source = ui.rows.find((p) => p.ID === last?.Provider);
  const account = ui.subscription;
  const connected = !!preview?.Connected;
  // 异步预览可能晚于接入完成才返回，旧结果不能覆盖新状态。
  const sequence = useRef(0);
  async function refresh() {
    const ticket = ++sequence.current;
    try {
      const next = await api().CodexPreview();
      if (ticket !== sequence.current) return;
      set(next);
      fail("");
      return next;
    } catch (e) {
      if (ticket === sequence.current) {
        set(undefined);
        fail(String(e));
      }
    }
  }
  useEffect(() => {
    if (busy || confirm || resume) return;
    const check = () => {
      void refresh();
    };
    check();
    window.addEventListener("focus", check);
    const timer = setInterval(check, 5000);
    return () => {
      sequence.current++;
      window.removeEventListener("focus", check);
      clearInterval(timer);
    };
  }, [running, state?.Address, busy, confirm, resume]);
  const sameAddress =
    preview?.Address === (running ? state?.Address : "127.0.0.1:" + port);
  function rebind(target: string) {
    if (!preview) return;
    reconnect(false);
    run(async () => {
      if (!running)
        await (provider === -3
          ? api().StartUnified(Number(port))
          : api().Start(provider, "", Number(port)));
      try {
        await api().RebindCodex(
          target,
          preview.Revision,
          provider,
          running ? state?.Account || 0 : 0,
        );
      } catch (e) {
        if (!running) await api().Stop();
        throw e;
      } finally {
        await refresh();
      }
    }, "后续请求将转发到 " + target);
  }
  function prepare() {
    run(async () => {
      const next = await api().CodexPreview();
      sequence.current++;
      set(next);
      fail("");
      if (next.Connected !== connected) {
        ui.say("接入状态已更新，请核对后操作");
        return;
      }
      ask(true);
    });
  }
  function apply() {
    if (!preview) return;
    const revision = preview.Revision;
    ask(false);
    run(async () => {
      const latest = await api().CodexPreview();
      if (latest.Revision !== revision) {
        set(latest);
        ui.say("配置刚刚变更，预览已更新，请重新确认");
        if (latest.Connected === connected) ask(true);
        return;
      }
      if (!connected && !running)
        await (provider === -3
          ? api().StartUnified(Number(port))
          : api().Start(provider, "", Number(port)));
      try {
        if (!connected && provider === -3 && menu.length)
          await api().SetCodexList(menu, revision);
        else await api().SetCodexApp(connected ? "" : model, revision);
        markRestored(connected);
        ui.say(
          connected
            ? "已还原配置，请重开 Codex"
            : "配置已写入，请重开 Codex 并新建会话",
        );
      } catch (e) {
        if (!connected && !running) await api().Stop();
        const current = await refresh();
        if (
          current &&
          current.Revision !== revision &&
          current.Connected === connected &&
          !current.Conflict
        ) {
          ui.say("配置变更，已刷新预览，请核对后确认");
          ask(true);
          return;
        }
        throw e;
      } finally {
        await refresh();
      }
    });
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
                      ? last
                        ? (last.Status >= 200 && last.Status < 300
                            ? "请求成功"
                            : "请求异常") +
                          " · HTTP " +
                          last.Status +
                          " · " +
                          new Date(last.At).toLocaleTimeString()
                        : "已配置 · 等待请求，改动后请重开 Codex"
                      : !running
                        ? "已保留配置 · 网关未启动"
                        : sameAddress
                          ? "网关已重启 · 等待恢复"
                          : "端口已变更 · 请恢复原端口或重新接入")}
          </small>
          {last && (
            <small style={{ overflowWrap: "anywhere" }}>
              请求 {last.Requested || "未知"} →{" "}
              {source?.Name ||
                (last.Provider === -2
                  ? "ChatGPT 订阅"
                  : last.Provider
                    ? "供应商 #" + last.Provider
                    : "未选定供应商")}{" "}
              · {last.Upstream || "未选定模型"}
            </small>
          )}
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
        {(provider === -3 && !connected) || !!preview?.IDs?.length ? (
          <DirectoryPicker
            multiple
            name="Codex 桌面端"
            models={ui.directory.filter((m) => !m.Hidden && m.Responses)}
            value={connected ? preview?.IDs || [] : menu}
            disabled={connected || busy}
            change={(ids) => {
              setMenu(ids);
              pick({ id: provider, model: ids[0] || "" });
            }}
          />
        ) : (
          <ModelPicker
            directory={provider === -3 ? ui.directory : undefined}
            name="Codex 桌面端"
            sources={!running && provider !== -3 ? ui : undefined}
            value={
              !connected && running && state?.Model
                ? "接入后 · " + model
                : model
            }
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
            locked={
              (connected && !preview?.Current) ||
              !!(running && state?.Model) ||
              (!selected?.Enabled &&
                provider !== -3 &&
                provider !== -1 &&
                !state?.PlanID)
            }
            refresh={
              provider > 0 ? () => ui.refreshModels(provider) : undefined
            }
            change={(target) =>
              connected
                ? target !== model && rebind(target)
                : pick({ id: provider, model: target })
            }
          />
        )}
        {connected &&
          !preview?.Conflict &&
          !preview?.Current &&
          sameAddress && (
            <button
              className="primary"
              disabled={
                busy ||
                (!selected?.Enabled &&
                  provider !== -3 &&
                  provider !== -1 &&
                  !state?.PlanID)
              }
              onClick={() => reconnect(true)}
            >
              恢复接入
            </button>
          )}
        <button
          disabled={busy || !preview || (!connected && !model)}
          onClick={prepare}
        >
          {connected ? "断开并还原" : "接入"}
        </button>
      </div>
      <div className="row codexIdentity">
        <button onClick={() => ui.nav(6)} title="查看登录身份和额度">
          {account ? identityLabel(account, ui.masked) : "查看 Codex 登录账号"}
          {account?.Identity?.Type === "chatgpt" &&
            account.Identity.PlanType &&
            " · " + account.Identity.PlanType}
        </button>
        <small>
          {account &&
            "身份查询于 " + new Date(account.At).toLocaleString() + " · "}
          {preview?.Current
            ? "模型请求使用网关供应商的凭证，登录身份不决定计费。"
            : "登录身份取自本机 Codex，切换账号后请刷新。"}
        </small>
      </div>
      {preview && (preview.Current || (restored && !connected)) && (
        <div className="row bindingActions">
          <RestartCodex ui={ui} revision={preview.Revision} />
          {last && <button onClick={() => ui.nav(4)}>查看用量</button>}
          {preview.Current ? (
            <small>
              切换后，使用此配置的桌面端和 CLI 从下一次请求起转发到新模型。Codex
              内显示的名称可能不变。
            </small>
          ) : (
            <small>已还原，重启后使用原配置。</small>
          )}
        </div>
      )}
      {resume && preview && (
        <Dialog title="恢复 Codex 接入" busy={busy} close={() => reconnect(false)}>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              rebind(model);
            }}
          >
            <h2>恢复 Codex 接入？</h2>
            <b>
              {provider === -3
                ? "统一目录"
                : state?.PlanID
                  ? "ChatGPT 订阅"
                  : selected?.Name || "别名路由"}{" "}
              · {model}
            </b>
            <p>
              {preview.Address} ·{" "}
              {state?.PlanID
                ? "授权 " + state.PlanID.slice(0, 8)
                : running && state?.Account
                  ? "密钥 #" + state.Account
                  : "使用当前路由的可用密钥"}
            </p>
            <p>
              共享这份配置的桌面端和 CLI
              请求将发往上述供应商，请确认密钥和数据去向。
            </p>
            <div className="row end">
              <button type="button" autoFocus disabled={busy} onClick={() => reconnect(false)}>
                取消
              </button>
              <button className="primary" disabled={busy}>
                {running ? "确认恢复" : "启动网关并恢复"}
              </button>
            </div>
          </form>
        </Dialog>
      )}
      {confirm && preview && (
        <Dialog title={connected ? "还原 Codex 配置" : "接入 Codex 桌面端"} busy={busy} close={() => ask(false)}>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              apply();
            }}
          >
            <h2>{connected ? "还原 Codex 配置？" : "接入 Codex 桌面端？"}</h2>
            <p style={{ overflowWrap: "anywhere" }}>{preview.Path}</p>
            <div className="bindingChanges">
              {[
                ["model", preview.OriginalModel || "默认", model],
                [
                  "model_provider",
                  preview.OriginalProvider || "默认",
                  "seikogw",
                ],
                ["model_providers.seikogw", "无", "本机地址 · 访问令牌已隐藏"],
              ].map(([k, a, b]) => (
                <div key={k}>
                  <code>{k}</code>
                  <span>{connected ? b : a}</span> → <b>{connected ? a : b}</b>
                </div>
              ))}
            </div>
            {!!(connected
              ? preview.IDs?.length
              : provider === -3 && menu.length) && (
              <p>
                模型目录 seikogw-models.json · 首项为默认，重开后在 Codex
                切换。未知上下文暂用 8192。
                {(connected ? preview.IDs || [] : menu).join("、")}
              </p>
            )}
            {preview.Conflict && (
              <p className="bad">
                接入字段已被外部修改，请先检查冲突。未覆盖配置。
              </p>
            )}
            <p>
              {connected
                ? "只还原默认模型和供应商，移除 SeikoGW 配置。保留其他改动，遇到接入字段冲突时停止并保留备份。"
                : "先保存同目录备份 seikogw-backup.json，再设置默认模型和供应商。使用独立令牌，该配置发出的 Responses 请求统一按所选模型路由。"}{" "}
            </p>
            <b>
              {!connected &&
                (state?.PlanID
                  ? "ChatGPT 订阅"
                  : selected?.Name || "别名路由") + " · "}
              {model} ·{" "}
              {connected
                ? preview.Address
                : state?.Address && running
                  ? state.Address
                  : "127.0.0.1:" + port}
            </b>
            <p>
              影响共享此配置的桌面端和
              CLI。已有会话可能显示原模型，请新建会话并核对网关请求记录。请完全退出并重开
              Codex。网关以相同端口重启后可直接恢复接入。
            </p>
            <div className="row end">
              <button type="button" autoFocus disabled={busy} onClick={() => ask(false)}>
                取消
              </button>
              <button className="primary" disabled={busy || preview.Conflict}>
                {connected
                  ? "确认还原"
                  : running
                    ? "确认接入"
                    : "启动网关并接入"}
              </button>
            </div>
          </form>
        </Dialog>
      )}
    </div>
  );
}
