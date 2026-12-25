// WorkBuddy.tsx：为 WorkBuddy 选择要发布的模型，预览配置差异后再写入。
import { useRef, useState, useEffect } from "react";
import { api, type BuddyState } from "./desktop";
import type { DesktopUI } from "./useDesktop";
import { DirectoryPicker } from "./DirectoryPicker";
import { Switch } from "./common";
import code from "@lobehub/icons-static-svg/icons/codebuddy-color.svg";
import work from "@lobehub/icons-static-svg/icons/workbuddy-color.svg";
export function WorkBuddy({
  ui,
  ide = false,
}: {
  ui: DesktopUI;
  ide?: boolean;
}) {
  const client = ide ? "codebuddy" : "workbuddy",
    name = ide ? "CodeBuddy IDE" : "WorkBuddy";
  const [view, set] = useState<BuddyState>(),
    [draft, pick] = useState<string[]>(),
    [issue, error] = useState("");
  useEffect(() => {
    let live = true;
    api()
      .BuddyStatus(client)
      .then((v) => {
        if (live) {
          set(v);
          error("");
        }
      })
      .catch((e) => {
        if (live) error(String(e));
      });
    return () => {
      live = false;
    };
  }, [ui.state]);
  const active = !!view?.IDs?.length,
    ids = draft ?? view?.IDs ?? [];
  const ref = useRef<HTMLDialogElement>(null);
  const [pending, stage] = useState<{
    snapshot: BuddyState;
    next?: string[];
  }>();
  function apply(next?: string[]) {
    if (!view) return;
    stage({ snapshot: view, next });
    ref.current?.showModal();
  }
  function accept() {
    if (!pending) return;
    const { snapshot, next } = pending;
    ref.current?.close();
    if (!next) {
      ui.run(
        () => api().RestartBuddy(client, snapshot.Revision),
        "已请求重开 " + name,
      );
      return;
    }
    ui.run(async () => {
      await api().SetBuddy(client, next, Number(ui.port), snapshot.Revision);
      pick(undefined);
    }, "已更新，请退出并重开 " + name);
  }
  return (
    <div className="agentBox">
      <div className="row">
        <img src={ide ? code : work} width="24" alt="" />
        <div className="grow">
          <b>{name}</b>
          <small>
            {issue ||
              view?.Warning ||
              (active
                ? "已写入 " +
                  view?.IDs?.length +
                  " 个模型" +
                  (ui.state?.Route === -3 && ui.running
                    ? " · 网关运行中，改动后请重启"
                    : " · 网关未连接")
                : "未接入 · 可自定义模型菜单")}
          </small>
        </div>
        <DirectoryPicker
          multiple
          models={ui.directory.filter((m) => !m.Hidden && m.Chat)}
          name={name}
          value={ids}
          change={pick}
          disabled={ui.busy}
        />
        {active && draft && (
          <button onClick={() => apply(ids)} disabled={ui.busy}>
            同步
          </button>
        )}
        <Switch
          label={name + " 接入"}
          on={active}
          toggle={() => {
            if (!ui.busy && view && !issue) {
              if (!active && !ids.length) ui.say("请先选择模型列表");
              else apply(active ? [] : ids);
            }
          }}
        />
      </div>
      <div className="clientOptions">
        <details>
          <summary>配置说明与重启</summary>
          <p>
            {view?.Path} ·
            仅同步所选模型，保留其他来源。订阅不支持输出上限，客户端发送该参数时会失败。
          </p>
          {(!ide || !view?.Warning) && (
            <button
              disabled={ui.busy || !view || !!issue || !!view.Warning}
              onClick={() => apply()}
            >
              重启 {name}
            </button>
          )}
        </details>
        {ide && (
          <details className="clientAccounts">
            <summary>
              CodeBuddy CLI · {active ? "复制启动命令" : "请先同步上方模型"}
            </summary>
            <small>
              与 IDE 共享用户目录。请在已安装 codebuddy
              的终端执行，项目级模型设置可能覆盖全局配置。
            </small>
            {view?.IDs?.map((id) => (
              <div key={id} className="row">
                <code className="grow">{id}</code>
                <button
                  disabled={!ui.running || ui.busy}
                  onClick={() =>
                    ui.run(
                      async () =>
                        ui.copy(
                          await api().CodeBuddyCommand(id, view.Revision),
                        ),
                      "已复制启动命令",
                    )
                  }
                >
                  复制启动命令
                </button>
              </div>
            ))}
          </details>
        )}
      </div>
      <dialog
        className="restartDialog"
        ref={ref}
        aria-label={name + " 配置确认"}
      >
        {pending && (
          <>
            <h2>
              {pending.next
                ? pending.next.length
                  ? "同步到 " + name + "？"
                  : "断开并还原 " + name + "？"
                : "退出并重开 " + name + "？"}
            </h2>
            {pending.next ? (
              <>
                <small style={{ overflowWrap: "anywhere" }}>
                  {pending.snapshot.Path}
                </small>
                <div
                  style={{
                    maxHeight: "36vh",
                    overflow: "auto",
                    overflowWrap: "anywhere",
                  }}
                >
                  {(pending.snapshot.IDs ?? [])
                    .filter((id) => !pending.next?.includes(id))
                    .map((id) => (
                      <p key={id} style={{ color: "#b33132" }}>
                        − {id}
                      </p>
                    ))}
                  {pending.next.map((id, i) => (
                    <p key={id}>
                      {pending.snapshot.IDs?.includes(id) ? "保留" : "新增"} ·{" "}
                      {i + 1}　{id}
                    </p>
                  ))}
                </div>
                <p>
                  {pending.next.length
                    ? "将写入本机网关地址和专属密钥，首次接入时在本机备份原配置。使用模型会消耗所选账号的额度。"
                    : "撤销专属密钥。若文件已有其他变更，仅移除托管条目。"}{" "}
                  保留其他来源的模型。重开 {name} 后生效。
                </p>
              </>
            ) : (
              <p>任务可能中断，请先保存工作。退出超时不会强制结束进程。</p>
            )}
            <div className="row end">
              <button autoFocus onClick={() => ref.current?.close()}>
                取消
              </button>
              <button disabled={ui.busy} className="primary" onClick={accept}>
                {pending.next
                  ? pending.next.length
                    ? "确认同步"
                    : "断开并还原"
                  : "退出并重开"}
              </button>
            </div>
          </>
        )}
      </dialog>
    </div>
  );
}
