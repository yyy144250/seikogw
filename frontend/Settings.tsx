import { useState } from "react";
import type { BackupView } from "./desktop";
import { api } from "./desktop";
import { AlertSettings } from "./AlertCenter";
import { Switch } from "./common";
import type { DesktopUI } from "./useDesktop";
export function Settings({
  category,
  login,
  setLogin,
  run,
  readDirectory,
  busy,
}: DesktopUI & { category: string }) {
  const [summary, set] = useState(""),
    [backups, list] = useState<string[]>([]),
    [preview, show] = useState<{ stamp: string; v: BackupView }>();
  return (
    <>
      {category === "通用" && (
        <article>
          <h2>后台运行</h2>
          <p>
            关闭窗口后仍运行。点击菜单栏 Seiko
            可重新打开或退出。已同步客户端会在应用重开时恢复统一网关。
          </p>
          <div className="row">
            <span className="grow">
              登录时打开 SeikoGW{" "}
              {login === 2 ? "· 需在系统设置批准" : login < 0 ? "· 不可用" : ""}
            </span>
            {login >= 0 && (
              <Switch
                on={login === 1}
                label="登录时打开"
                toggle={() =>
                  run(async () =>
                    setLogin(await api().Login(login === 1 ? 0 : 1)),
                  )
                }
              />
            )}
          </div>
        </article>
      )}
      {category === "通用" && <AlertSettings />}
      {category === "备份与诊断" && (
        <article className="routeEditor">
          <h2>本机备份与诊断</h2>
          <p>
            备份统一目录的隐藏项、路由组和单价。仅供当前本机数据库使用，不含密钥、授权和历史记录。恢复前会自动备份当前设置。
          </p>
          <div className="row">
            <button
              disabled={busy}
              onClick={() =>
                run(async () => {
                  const v = await api().BackupCatalog();
                  set("已保存 " + v.Path);
                  list((await api().CatalogBackups()) || []);
                })
              }
            >
              创建备份
            </button>
            <button
              disabled={busy}
              onClick={() =>
                run(async () => {
                  set(await api().InspectCatalog());
                  list((await api().CatalogBackups()) || []);
                })
              }
            >
              检查配置并列出备份
            </button>
          </div>
          <small style={{ overflowWrap: "anywhere" }}>{summary}</small>
          {backups.map((stamp) => (
            <div key={stamp}>
              <div className="row">
                <span className="grow">
                  {new Date(Number(stamp.slice(0, 13))).toLocaleString()}
                </span>
                <button
                  disabled={busy}
                  onClick={() =>
                    run(async () =>
                      show({ stamp, v: await api().RestoreCatalog(stamp, "") }),
                    )
                  }
                >
                  预览
                </button>
              </div>
              {preview?.stamp === stamp && (
                <div className="row">
                  <span className="grow">
                    {preview.v.Summary} · 允许付费的组 {preview.v.Paid} 个
                  </span>
                  <button onClick={() => show(undefined)}>取消</button>
                  <button
                    disabled={busy}
                    onClick={() =>
                      run(async () => {
                        await api().RestoreCatalog(stamp, preview.v.Revision);
                        show(undefined);
                        set("已恢复，请重新检查配置");
                        list((await api().CatalogBackups()) || []);
                        await readDirectory();
                      })
                    }
                  >
                    按预览恢复配置
                  </button>
                </div>
              )}
            </div>
          ))}
        </article>
      )}
    </>
  );
}
