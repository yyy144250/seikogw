import { Dialog } from "./Panel";
// CodexApp.tsx：预览、接入、还原 Codex 桌面端配置，并显示最近一次网关请求结果。
import { identityLabel } from "./subscription";
import { RestartCodex } from "./RestartCodex";
import { useEffect, useRef, useState } from "react";
import { codexAdditions } from "./selection";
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
  const [preserve, setPreserve] = useState(true);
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
    : provider === -3
      ? menu[0] || ""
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
  const multiple = connected ? !!preview?.IDs?.length : provider === -3;
  const separate = multiple && (connected ? !!preview?.Separate : preserve);
  const ids = connected ? preview?.IDs || [] : menu;
  const available = ui.directory.filter((m) => !m.Hidden && m.Responses);
  const plans = codexAdditions(available, ids);
  const mode = separate ? "保留原生 · 切换供应商" : "同一菜单 · 统一网关";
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
    run(
      async () => {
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
      },
      multiple ? "已恢复 SeikoGW 模型目录" : "后续请求将转发到 " + target,
    );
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
        if (!connected && multiple) {
          if (separate) await api().SetCodexProvider(menu, revision);
          else await api().SetCodexList(menu, revision);
        } else {
          await api().SetCodexApp(connected ? "" : model, revision);
          if (connected && multiple) {
            setMenu(ids.filter((id) => available.some((m) => m.ID === id)));
            setPreserve(true);
          }
        }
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
                            ? "网关已响应"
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
        {multiple ? (
          <DirectoryPicker
            multiple
            name="Codex 桌面端"
            models={available}
            value={ids}
            disabled={connected || busy}
            change={setMenu}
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
          disabled={busy || !preview || preview.InUse || (!connected && !model)}
          onClick={prepare}
        >
          {connected ? "断开并还原" : "接入"}
        </button>
      </div>
      {multiple && (
        <div className="codexMode">
          {connected ? (
            <b>{mode}</b>
          ) : (
            <div className="row" role="group" aria-label="Codex 模型菜单">
              <button
                disabled={busy}
                aria-pressed={preserve}
                onClick={() => setPreserve(true)}
              >
                保留原生 · 切换供应商
              </button>
              <button
                disabled={busy}
                aria-pressed={!preserve}
                onClick={() => setPreserve(false)}
              >
                同一菜单 · 统一网关
              </button>
            </div>
          )}
          <small>
            {separate
              ? "保留原来的默认模型和菜单。重开 Codex，在设置中把模型供应商切到 SeikoGW，再新建对话。切回 OpenAI 可用原生模型。需要支持切换供应商的版本。"
              : "Codex 菜单只显示已选模型，全部经 SeikoGW 转发。要同时看到 GPT 和自定义模型，请一起勾选已授权的 ChatGPT 订阅模型。"}
          </small>
          {preview?.InUse ? (
            <small className="bad">
              当前配置仍在使用 SeikoGW，请先在 Codex
              切回原供应商和原模型，再断开。
            </small>
          ) : connected ? (
            <small>
              更换方式或模型请先断开并还原。仍可用的模型会在本页保留勾选。
            </small>
          ) : (
            !separate && (
              <div className="row">
                {!plans.size && (
                  <button disabled={busy} onClick={() => ui.nav(1)}>
                    前往供应商授权 ChatGPT
                  </button>
                )}
                {Array.from(plans, ([key, plan]) => (
                  <button
                    key={key}
                    disabled={busy || !plan.ids.length}
                    onClick={() => setMenu([...menu, ...plan.ids])}
                  >
                    {plan.ids.length
                      ? "加入 " +
                        plan.label +
                        " 的 " +
                        plan.ids.length +
                        " 个模型"
                      : plan.label + " 已全部加入"}
                  </button>
                ))}
              </div>
            )
          )}
        </div>
      )}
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
            ? separate
              ? "仅选择 SeikoGW 时使用网关配置的账号。"
              : "网关按所选线路使用账号，登录身份不决定计费。"
            : "登录身份取自本机 Codex，切换账号后请刷新。"}
        </small>
      </div>
      {preview && (preview.Current || (restored && !connected)) && (
        <div className="row bindingActions">
          <RestartCodex ui={ui} revision={preview.Revision} />
          {last && <button onClick={() => ui.nav(4)}>查看用量</button>}
          {preview.Current ? (
            multiple ? null : (
              <small>
                切换后，使用此配置的桌面端和 CLI
                从下一次请求起转发到新模型。Codex 内显示的名称可能不变。
              </small>
            )
          ) : (
            <small>已还原，重启后使用原配置。</small>
          )}
        </div>
      )}
      {resume && preview && (
        <Dialog
          title="恢复 Codex 接入"
          busy={busy}
          close={() => reconnect(false)}
        >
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
              · {multiple ? mode + " · " + ids.length + " 个模型" : model}
            </b>
            <p>
              {preview.Address} ·{" "}
              {multiple
                ? "按目录所选来源转发"
                : state?.PlanID
                  ? "授权 " + state.PlanID.slice(0, 8)
                  : running && state?.Account
                    ? "密钥 #" + state.Account
                    : "使用当前路由的可用密钥"}
            </p>
            <p>
              {multiple
                ? "恢复后，选用 SeikoGW 的请求按已选模型转发。"
                : "共享这份配置的桌面端和 CLI 请求将发往上述供应商，请确认密钥和数据去向。"}
            </p>
            <div className="row end">
              <button
                type="button"
                autoFocus
                disabled={busy}
                onClick={() => reconnect(false)}
              >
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
        <Dialog
          title={connected ? "还原 Codex 配置" : "接入 Codex 桌面端"}
          busy={busy}
          close={() => ask(false)}
        >
          <form
            onSubmit={(e) => {
              e.preventDefault();
              apply();
            }}
          >
            <h2>{connected ? "还原 Codex 配置？" : "接入 Codex 桌面端？"}</h2>
            <p style={{ overflowWrap: "anywhere" }}>{preview.Path}</p>
            <div className="bindingChanges">
              {(separate
                ? [
                    [
                      "model_providers.seikogw",
                      "无",
                      "本机地址 · 访问令牌已隐藏",
                    ],
                    ["model_catalog_url", "无", "仅 SeikoGW 使用的本机目录"],
                  ]
                : [
                    [
                      "model",
                      preview.OriginalModel || "默认",
                      connected && multiple ? "菜单内模型" : model,
                    ],
                    [
                      "model_provider",
                      preview.OriginalProvider || "默认",
                      "seikogw",
                    ],
                    [
                      "model_providers.seikogw",
                      "无",
                      "本机地址 · 访问令牌已隐藏",
                    ],
                  ]
              ).map(([k, a, b]) => (
                <div key={k}>
                  <code>{k}</code>
                  <span>{connected ? b : a}</span> → <b>{connected ? a : b}</b>
                </div>
              ))}
            </div>
            {multiple && (
              <p style={{ overflowWrap: "anywhere" }}>
                {separate
                  ? "默认模型、供应商和原生目录保持不变。"
                  : "seikogw-models.json 会替换默认菜单。首项为默认，包含的订阅模型也走网关。"}
                {ids
                  .map((id) => {
                    const m = available.find((m) => m.ID === id);
                    return m ? m.Name + " · " + m.Source.Label : id;
                  })
                  .join("、")}
              </p>
            )}
            {preview.Conflict && (
              <p className="bad">
                接入字段已被外部修改，请先检查冲突。未覆盖配置。
              </p>
            )}
            <p>
              {separate
                ? connected
                  ? "移除 SeikoGW 供应商并保留其他设置。"
                  : "先保存同目录备份 seikogw-backup.json，再注册 SeikoGW。选择此供应商时才通过网关请求模型。"
                : connected
                  ? "只还原默认模型和供应商，移除 SeikoGW 配置。保留其他改动，遇到接入字段冲突时停止并保留备份。"
                  : "先保存同目录备份 seikogw-backup.json，再设置默认模型和供应商。使用独立令牌，该配置发出的 Responses 请求统一按所选模型路由。"}{" "}
            </p>
            <b>
              {!connected &&
                !multiple &&
                (state?.PlanID
                  ? "ChatGPT 订阅"
                  : selected?.Name || "别名路由") + " · "}
              {multiple ? mode : model} ·{" "}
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
              <button
                type="button"
                autoFocus
                disabled={busy}
                onClick={() => ask(false)}
              >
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
