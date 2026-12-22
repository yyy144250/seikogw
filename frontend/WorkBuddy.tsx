import { useState, useEffect } from "react";
import { api, type BuddyState } from "./desktop";
import type { DesktopUI } from "./useDesktop";
import { DirectoryPicker } from "./DirectoryPicker";
import { Switch } from "./common";
import work from "@lobehub/icons-static-svg/icons/workbuddy-color.svg";
export function WorkBuddy({ ui }: { ui: DesktopUI }) {
  const [view, set] = useState<BuddyState>(),
    [draft, pick] = useState<string[]>(),
    [issue, error] = useState("");
  useEffect(() => {
    let live = true;
    api()
      .WorkBuddyState()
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
  function apply(next: string[]) {
    if (!view) return;
    if (
      !next.length &&
      !window.confirm("从 WorkBuddy 移除 SeikoGW 添加的模型？")
    )
      return;
    ui.run(async () => {
      await api().SetWorkBuddy(next, Number(ui.port), view.Revision);
      pick(undefined);
    }, "已更新，请退出并重开 WorkBuddy");
  }
  return (
    <div className="agentBox">
      <div className="row">
        <img src={work} width="24" alt="" />
        <div className="grow">
          <b>WorkBuddy</b>
          <small>
            {issue ||
              (active
                ? "已写入 " +
                  view?.IDs?.length +
                  " 个模型" +
                  (ui.state?.Route === -3 && ui.running
                    ? " · 统一网关运行中"
                    : " · 网关未连接")
                : "选择要出现在原生菜单中的模型")}
          </small>
        </div>
        <DirectoryPicker
          multiple
          models={ui.directory.filter((m) => !m.Hidden && m.Chat)}
          name="WorkBuddy"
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
          label="WorkBuddy 接入"
          on={active}
          toggle={() => {
            if (!ui.busy && view && !issue) {
              if (!active && !ids.length) ui.say("请先选择模型列表");
              else apply(active ? [] : ids);
            }
          }}
        />
      </div>
      <details>
        <summary>详情</summary>
        <p>
          {view?.Path} ·
          仅同步所选模型，保留其他来源。订阅不支持输出上限，客户端发送该参数时会失败。
        </p>
      </details>
    </div>
  );
}
