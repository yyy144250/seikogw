import type { Extension, useExtensions } from "./useExtensions";
import { useContext, useState } from "react";
import { ChartPie, FolderPlus, Puzzle, RotateCw, Ticket } from "lucide-react";
import { api } from "./desktop";
import { Navigate } from "./Advice";
import { Page } from "./navigation";
import { Panel } from "./Panel";
import "./styles/extensions.css";

const summary = "usage:read-summary",
  cost = "usage:read-cost",
  selected = "request:read-selected";
const permission: Record<string, string> = {
  [summary]: "读取本机出口用量统计",
  [cost]: "查看已计价金额",
  [selected]: "使用所选请求的脱敏摘要",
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
type Host = ReturnType<typeof useExtensions>;

function BuiltinRow({
  item,
  host,
  inspect,
}: {
  item: Extension;
  host: Host;
  inspect: () => void;
}) {
  const nav = useContext(Navigate);
  const ticket = item.id === "seikogw.issue-report";
  const active = item.state === "active";
  const Icon = ticket
    ? Ticket
    : item.id === "seikogw.usage-insights"
      ? ChartPie
      : Puzzle;
  return (
    <div className="extBuiltin" role="group" aria-label={item.name || item.id}>
      <span className={ticket ? "extGlyph ticket" : "extGlyph"}>
        <Icon />
      </span>
      <div className="extSummary">
        <div className="row">
          <b>{item.name || item.id}</b>
          <small className={active ? "extOn" : ""}>
            {states[item.state] || item.state}
          </small>
        </div>
        <small>
          {item.detail ||
            (ticket
              ? "从「概览 → 最近活动」打开网关请求，在详情里点「生成工单」。"
              : item.description)}
        </small>
      </div>
      <div className="row extActions">
        {active &&
          item.contributes.pages?.map((page) => (
            <button
              className="primary"
              disabled={host.busy}
              key={page.id}
              onClick={() => host.open(item.id, page.id)}
            >
              打开{page.title}
            </button>
          ))}
        {active && ticket && nav && (
          <button disabled={host.busy} onClick={() => nav(Page.home)}>
            前往概览
          </button>
        )}
        <button disabled={host.busy} onClick={inspect}>
          {item.state === "disabled" ? "查看并启用" : "详情与权限"}
        </button>
      </div>
    </div>
  );
}

export function ExtensionCenter({ host }: { host: Host }) {
  const { list, message, busy, act } = host;
  const builtins = list?.filter((x) => x.builtin);
  const local = list?.filter((x) => !x.builtin);
  const [dialog, show] = useState<{ item: Extension; mode: Mode }>();
  const change = (item: Extension, action: string, notice: string) =>
    act(async () => {
      show(undefined);
      await api().ChangeExtension(item.id, action);
    }, notice);
  const reload = (item: Extension) =>
    act(async () => {
      await api().ChangeExtension(item.id, "reload");
      const current = (await api().Extensions())?.find((x) => x.id === item.id);
      if (current?.state === "disabled" && current.digest !== item.digest)
        show({ item: current, mode: "detail" });
    }, "已重新读取目录，旧页面已关闭。请核对状态后打开新页面。");
  const pick = () =>
    act(async () => {
      const item = await api().PickExtension();
      if (item) show({ item, mode: "preview" });
    });
  const x = dialog?.item;
  return (
    <>
      {message && (
        <div role="status" className="extNote">
          {message}
        </div>
      )}
      {!list && !message && <p>正在读取扩展…</p>}
      {!!builtins?.length && (
        <article className="extensionCenter">
          <div className="row">
            <h2 className="grow">内置扩展</h2>
            <small>随应用提供，按需授权</small>
          </div>
          {builtins.map((item) => (
            <BuiltinRow
              key={item.id}
              item={item}
              host={host}
              inspect={() => show({ item, mode: "detail" })}
            />
          ))}
          {local?.some((project) =>
            builtins.some((b) => b.name && b.name === project.name),
          ) && (
            <small>
              同名的本地扩展仍保留原有设置，与内置版本分别授权。使用其中一个版本即可。
            </small>
          )}
        </article>
      )}
      <article className="extensionCenter">
        <div className="row">
          <h2 className="grow">本地扩展</h2>
          <button disabled={busy} onClick={pick}>
            <FolderPlus />
            加载本地扩展
          </button>
        </div>
        <small>
          只加载已审阅的本地项目。SeikoGW 不会自动安装依赖或运行构建命令。
        </small>
        {local?.length === 0 && (
          <div className="extEmpty">
            <Puzzle />
            <b>还没有本地扩展</b>
            <small>选择包含 seikogw.extension.json 的项目根目录。</small>
          </div>
        )}
        {local?.map((item) => (
          <div className="extRow" key={item.id}>
            <div className="row">
              <b>{item.name || item.id}</b>
              {item.version && <small>v{item.version}</small>}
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
                {item.state === "disabled" ? "查看并启用" : "详情与权限"}
              </button>
              <button disabled={busy} onClick={() => reload(item)}>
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
        <details>
          <summary>如何更新本地扩展？</summary>
          <p>
            在项目目录重新构建后点「重新加载」。文件有变化时，核对内容并重新选择权限。若构建失败，修复后可再次加载，无需重启
            SeikoGW。
          </p>
        </details>
      </article>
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
              {x.name || x.id}
              {x.version && " · " + x.version}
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
                {x.detail && (
                  <div role="status" className="extNote">
                    {x.detail}
                  </div>
                )}
                <p>{x.description}</p>
                {!x.builtin && x.contributes && (
                  <small>
                    提供功能 ·{" "}
                    {[
                      ...(x.contributes.pages || []),
                      ...(x.contributes.commands || []),
                      ...(x.contributes.actions || []),
                    ]
                      .map((c) => c.title)
                      .join("、")}
                  </small>
                )}
                <small>
                  {x.builtin
                    ? "SeikoGW 内置"
                    : (x.author || "未知作者") + "（自行声明）"}{" "}
                  · {x.id}
                  {!!x.apiVersion && " · API v" + x.apiVersion}
                </small>
                {!x.builtin && <code>{x.directory}</code>}
                <b>申请权限</b>
                {dialog.mode === "detail" &&
                ["disabled", "active"].includes(x.state) ? (
                  <Grants
                    item={x}
                    busy={busy}
                    disable={() => change(x, "disable", "已停用并撤销授权。")}
                    save={(grants) =>
                      void act(
                        async () => {
                          show(undefined);
                          await api().EnableExtension(x.id, x.digest, grants);
                        },
                        x.state === "active"
                          ? "授权已更新。"
                          : "已启用，仅授予所选权限。",
                      )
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
    </>
  );
}

function Grants({
  item,
  busy,
  save,
  disable,
}: {
  item: Extension;
  busy: boolean;
  save: (grants: string[]) => void;
  disable: () => void;
}) {
  const [allowed, grant] = useState<string[]>(item.grants || []);
  const required = (p: string) =>
    item.builtin && (p === summary || p === selected);
  const missing = item.permissions?.some(
    (p) => required(p) && !allowed.includes(p),
  );
  return (
    <>
      {!item.builtin && <code>内容摘要 {item.digest}</code>}
      {item.permissions?.map((p) => (
        <label key={p} className="row">
          <input
            type="checkbox"
            required={required(p)}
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
          {item.builtin && <small>{required(p) ? "必选" : "可选"}</small>}
        </label>
      ))}
      {item.permissions?.includes(cost) && (
        <small>先允许读取统计，再选择是否包含已计价金额。</small>
      )}
      {item.state === "active" && !!item.contributes.pages?.length && (
        <small>更改授权会关闭已打开的扩展页面。</small>
      )}
      <div className="row">
        <button
          className="primary"
          disabled={busy || missing}
          onClick={() => save(allowed)}
        >
          {item.state === "active" ? "保存授权" : "确认并启用"}
        </button>
        {item.builtin && item.state === "active" && (
          <button disabled={busy} onClick={disable}>
            停用并撤销授权
          </button>
        )}
      </div>
    </>
  );
}
