// Settings.tsx：桌面设置页，例如开机启动。不在这里修改供应商密钥。
import { api } from "./desktop";
import { Switch } from "./common";
import type { DesktopUI } from "./useDesktop";
export function Settings({ login, setLogin, run }: DesktopUI) {
  return (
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
              run(async () => setLogin(await api().Login(login === 1 ? 0 : 1)))
            }
          />
        )}
      </div>
    </article>
  );
}
