import { KeyRound, ArrowRight, Plus, ChevronRight, Pencil } from "lucide-react";
import { api } from "./desktop";
import { CodeBuddyQuota } from "./CodeBuddyQuota";
import { Switch, logo, buddyURL } from "./common";
import type { DesktopUI } from "./useDesktop";
export function ProviderList({
  say,
  loadCatalog,
  catalog,
  busy,
  rows,
  current,
  run,
  choose,
  nav,
  popup,
}: Pick<
  DesktopUI,
  | "loadCatalog"
  | "catalog"
  | "say"
  | "busy"
  | "rows"
  | "current"
  | "run"
  | "choose"
  | "nav"
  | "popup"
>) {
  return (
    <div className="stack">
      {rows.map((p) => (
        <article key={p.ID}>
          <div className="row">
            <button
              className="bare grow"
              onClick={() => choose(current === p ? 0 : p.ID)}
            >
              {logo(p.URL)}
              <div className="grow">
                <b>{p.Name}</b>
                <small>
                  #{p.ID} · {p.URL}
                </small>
              </div>
              {p.Keys.length} 把密钥
              <ChevronRight className={current === p ? "down" : ""} />
            </button>
            <Switch
              label={"启停 " + p.Name}
              on={p.Enabled}
              toggle={() =>
                run(() => api().Toggle(p.ID, 0, !p.Enabled), "已更新供应商状态")
              }
            />
          </div>
          {current === p && (
            <div className="detail">
              {p.URL.replace(/\/+$/, "") === buddyURL && <CodeBuddyQuota />}
              {p.Keys.map((k) => (
                <div className="row key" key={k.ID}>
                  <KeyRound />
                  <button
                    onClick={() => popup("移除密钥", k.Name, String(k.ID))}
                  >
                    移除
                  </button>
                  <span className="grow">
                    #{k.ID}　{k.Name}
                  </span>
                  <small>
                    {k.Source === "env"
                      ? "环境变量"
                      : k.Source === "local"
                        ? "本地明文"
                        : "待补填"}
                  </small>
                  {k.Source !== "env" && (
                    <button
                      disabled={busy}
                      onClick={() =>
                        popup(
                          k.Source === "local" ? "更新本地密钥" : "补填密钥",
                          k.Name,
                          String(k.ID),
                        )
                      }
                    >
                      {k.Source === "local" ? "更新" : "补填密钥"}
                    </button>
                  )}
                  <button
                    disabled={
                      busy || !p.Enabled || !k.Enabled || k.Source === "pending"
                    }
                    onClick={() =>
                      run(async () => {
                        await api().SyncSource(p.ID, k.ID, "");
                        nav(2);
                      }, "已同步此账号的模型")
                    }
                  >
                    同步模型
                  </button>
                  <Switch
                    label={"启停 " + k.Name}
                    on={k.Enabled}
                    toggle={() =>
                      run(
                        () => api().Toggle(p.ID, k.ID, !k.Enabled),
                        "已更新密钥状态",
                      )
                    }
                  />
                </div>
              ))}
              {!p.Keys.length && <p>还没有密钥。仅本地免密服务可直接使用。</p>}
              <div className="row">
                <button onClick={() => popup("添加密钥")}>
                  <Plus />
                  添加密钥
                </button>
                <button onClick={() => popup("编辑供应商", p.Name, p.URL)}>
                  <Pencil />
                  编辑
                </button>
                <div className="grow" />
                <button
                  disabled={busy || !p.Enabled}
                  onClick={() =>
                    run(async () => {
                      const count = await loadCatalog(p.ID);
                      say("连接正常 · " + count + " 个模型");
                    })
                  }
                >
                  测试连接
                </button>
                <button onClick={() => popup("删除供应商", p.Name, "0")}>
                  删除
                </button>
                <button
                  disabled={busy || !p.Enabled}
                  onClick={() => {
                    nav(2);
                    if (!catalog(p.ID)) void run(() => loadCatalog(p.ID));
                  }}
                >
                  查看模型
                  <ArrowRight />
                </button>
              </div>
            </div>
          )}
        </article>
      ))}
    </div>
  );
}
