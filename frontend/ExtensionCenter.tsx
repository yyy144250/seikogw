import { useEffect, useState } from "react";
import { FolderPlus, Puzzle, RotateCw } from "lucide-react";
import { api } from "./desktop";
import { extensionEntries } from "./extensionEntries";
import { Panel } from "./Panel";
import "./styles/extensions.css";
type Item = { id: string; title: string };
export type Extension = {
  id: string;
  name: string;
  version: string;
  description: string;
  author: string;
  apiVersion: number;
  directory: string;
  detail: string;
  digest: string;
  state: string;
  permissions: string[] | null;
  grants: string[] | null;
  contributes: {
    pages: Item[] | null;
    commands: (Item & { page: string })[] | null;
    actions: Item[] | null;
  };
};
const permission: Record<string, string> = {
  "usage:read-summary": "读取本机出口用量统计",
  "usage:read-cost": "查看已计价金额",
  "request:read-selected": "使用手选请求的脱敏摘要",
};
const states: Record<string, string> = {
  active: "已启用",
  disabled: "已停用",
  failed: "加载失败",
  incompatible: "版本不兼容",
  unavailable: "目录不可用",
  loading: "正在读取",
};
type Mode = "preview" | "detail" | "remove";
export function useExtensions() {
  const [list, set] = useState<Extension[]>(),
    [message, note] = useState(""),
    [busy, lock] = useState(false);
  async function refresh() {
    set((await api().Extensions()) || []);
  }
  async function act(f: () => Promise<unknown>, ok = "") {
    if (busy) return;
    lock(true);
    note("");
    try {
      await f();
      await refresh();
      note(ok);
    } catch (e) {
      note(typeof e === "string" ? e : "扩展操作失败，请重新检查目录与权限。");
      try {
        await refresh();
      } catch {}
    } finally {
      lock(false);
    }
  }
  useEffect(() => {
    void act(async () => {});
  }, []);
  const open = (id: string, page: string) =>
    act(() => api().OpenExtension(id, page));
  return {
    list,
    message,
    busy,
    act,
    open,
    entries: extensionEntries(list, open),
  };
}
export function ExtensionCenter({
  host,
}: {
  host: ReturnType<typeof useExtensions>;
}) {
  const { list, message, busy, act } = host;
  const [dialog, show] = useState<{ item: Extension; mode: Mode }>();
  const change = (item: Extension, action: string, notice: string) =>
    act(async () => {
      show(undefined);
      await api().ChangeExtension(item.id, action);
    }, notice);
  const pick = () =>
    act(async () => {
      const item = await api().PickExtension();
      if (item) show({ item, mode: "preview" });
    });
  const x = dialog?.item;
  return (
    <article className="extensionCenter">
      <div className="row">
        <h2 className="grow">本地扩展</h2>
        <button className="primary" disabled={busy} onClick={pick}>
          <FolderPlus />
          加载本地扩展
        </button>
      </div>
      <p>
        仅限已审阅的本地开发扩展，请勿加载来源不明的代码。作者信息由扩展自述。加载不会安装依赖或运行构建命令。
      </p>
      {message && (
        <div role="status" className="extNote">
          {message}
        </div>
      )}
      {!list && !message && <p>正在读取本机扩展…</p>}
      {list?.length === 0 && (
        <div className="extEmpty">
          <Puzzle />
          <b>还没有本地扩展</b>
          <small>选择包含 seikogw.extension.json 的项目根目录。</small>
        </div>
      )}
      {list?.map((item) => (
        <div className="extRow" key={item.id}>
          <div className="row">
            <b>{item.name || item.id}</b>
            <small>v{item.version}</small>
            <small className={item.state === "active" ? "extOn" : ""}>
              {states[item.state] || item.state}
            </small>
          </div>
          <small>{item.detail || item.description}</small>
          <div className="row">
            {item.state === "active" &&
              item.contributes.pages?.map((p) => (
                <button
                  className="primary"
                  key={p.id}
                  disabled={busy}
                  onClick={() => host.open(item.id, p.id)}
                >
                  打开{p.title}
                </button>
              ))}
            <button
              disabled={busy}
              onClick={() => show({ item, mode: "detail" })}
            >
              详情与权限
            </button>
            <button
              disabled={busy}
              onClick={() =>
                change(item, "reload", "已重新读取目录，请核对扩展状态。")
              }
            >
              <RotateCw />
              重新加载
            </button>
            {item.state === "active" && (
              <button
                disabled={busy}
                onClick={() => change(item, "disable", "已停用")}
              >
                停用并撤销授权
              </button>
            )}
            <button
              className="bare"
              disabled={busy}
              onClick={() => show({ item, mode: "remove" })}
            >
              卸载
            </button>
          </div>
        </div>
      ))}
      {x && dialog && (
        <Panel
          title={
            dialog.mode === "remove"
              ? "卸载本地扩展"
              : dialog.mode === "preview"
                ? "检查本地扩展"
                : "扩展详情"
          }
          close={() => show(undefined)}
        >
          <div className="extDetails">
            <h3>
              {x.name} · {x.version}
            </h3>
            {dialog.mode === "remove" ? (
              <>
                <p>只移除本机注册与授权，保留项目目录和源码。</p>
                <button
                  disabled={busy}
                  onClick={() =>
                    change(x, "uninstall", "已卸载，源码目录已保留。")
                  }
                >
                  确认卸载
                </button>
              </>
            ) : (
              <>
                <p>{x.description}</p>
                <small>
                  {x.id} · API v{x.apiVersion} · {x.author}（自行声明）
                </small>
                <code>{x.directory}</code>
                <b>申请权限</b>
                {dialog.mode === "detail" &&
                ["disabled", "active"].includes(x.state) ? (
                  <Grants
                    item={x}
                    busy={busy}
                    save={(grants) =>
                      void act(async () => {
                        show(undefined);
                        await api().EnableExtension(x.id, x.digest, grants);
                      }, "已启用，仅授予所选权限。")
                    }
                  />
                ) : x.permissions?.length ? (
                  x.permissions.map((p) => (
                    <div key={p}>
                      {permission[p] || p} ·{" "}
                      {x.grants?.includes(p) ? "已授权" : "未授权"}
                    </div>
                  ))
                ) : (
                  <small>未申请数据权限</small>
                )}
                {dialog.mode === "preview" && (
                  <button
                    disabled={busy}
                    className="primary"
                    onClick={() =>
                      act(async () => {
                        show(undefined);
                        await api().RegisterExtension(x.digest);
                      }, "已添加，尚未启用。")
                    }
                  >
                    添加为停用状态
                  </button>
                )}
              </>
            )}
          </div>
        </Panel>
      )}
      <small>内置功能由 SeikoGW 提供，在「更多功能」中管理侧栏显示。</small>
    </article>
  );
}

function Grants({
  item,
  busy,
  save,
}: {
  item: Extension;
  busy: boolean;
  save: (grants: string[]) => void;
}) {
  const [allowed, grant] = useState<string[]>(item.grants || []);
  const summary = "usage:read-summary",
    cost = "usage:read-cost";
  return (
    <>
      <code>内容摘要 {item.digest}</code>
      {item.permissions?.map((p) => (
        <label key={p} className="row">
          <input
            type="checkbox"
            checked={allowed.includes(p)}
            disabled={busy || (p === cost && !allowed.includes(summary))}
            onChange={(e) =>
              grant(
                e.target.checked
                  ? [...allowed, p]
                  : allowed.filter(
                      (x) => x !== p && !(p === summary && x === cost),
                    ),
              )
            }
          />
          {permission[p] || p}
        </label>
      ))}
      <small>
        只勾选需要的权限。金额依赖用量统计。更改授权会关闭已打开的扩展页面。
      </small>
      <button className="primary" disabled={busy} onClick={() => save(allowed)}>
        {item.state === "active" ? "保存授权" : "确认并启用"}
      </button>
    </>
  );
}
