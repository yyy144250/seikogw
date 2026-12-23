import { DeviceUsage } from "./DeviceUsage";
import { useEffect, useState } from "react";
import { api } from "./desktop";
import type { DesktopUI } from "./useDesktop";

export type DeviceView = {
  Address: string;
  IPs: string[];
  Granted: string[];
  Sources: Record<string, string>;
};
export function Devices({ copy }: Pick<DesktopUI, "copy">) {
  const [view, set] = useState<DeviceView>(),
    [ip, choose] = useState(""),
    [raw, paste] = useState(""),
    [busy, lock] = useState(false),
    [note, notify] = useState("");
  useEffect(() => {
    if (busy) return;
    let live = true;
    async function refresh() {
      try {
        const v = await api().Devices();
        if (live) set(v);
      } catch (e) {
        if (live) notify(String(e));
      }
    }
    refresh();
    const id = setInterval(refresh, 5000);
    return () => {
      live = false;
      clearInterval(id);
    };
  }, [busy]);
  async function run(action: () => Promise<void>, msg = "") {
    lock(true);
    notify("");
    try {
      await action();
      notify(msg);
    } catch (e) {
      notify(String(e));
    } finally {
      lock(false);
    }
  }
  const addr = view?.Address;
  const ids = Object.keys(view?.Sources || {}).sort();
  return (
    <>
      {note && <p role="status">{note}</p>}
      <article className="runPanel">
        <div className="row">
          <h2 className="grow">共享本机用量</h2>
          <span className={addr ? "runReady" : "runNumbers"}>
            {addr || "未开启"}
          </span>
        </div>
        <small>
          仅向受信任的设备提供各 UTC
          日期的每小时用量摘要。对方可查询历史，无法调用模型。共享最长 24
          小时，退出应用后需重新配对。
        </small>
        {addr ? (
          <>
            <div className="row">
              <button
                disabled={busy}
                onClick={() =>
                  run(
                    () => api().StopSharing(),
                    "共享已关闭，所有邀请和授权已失效",
                  )
                }
              >
                关闭共享并撤销全部
              </button>
              <button
                disabled={busy}
                className="primary"
                onClick={() =>
                  run(
                    async () => copy(await api().UsageInvitation()),
                    "邀请已复制，请私下发送。仅最新一份有效，5 分钟内可使用一次。",
                  )
                }
              >
                复制只读邀请
              </button>
            </div>
            {view.Granted.map((id) => (
              <div key={id} className="row">
                <span className="grow">已授权 · {id.slice(0, 8)}</span>
                <button
                  disabled={busy}
                  onClick={() =>
                    run(
                      () => api().RevokeDevice(id),
                      "已禁止该设备继续读取。对方已获取的摘要仍可保留。",
                    )
                  }
                >
                  撤销
                </button>
              </div>
            ))}
          </>
        ) : (
          <div className="row">
            <select
              aria-label="本机私网地址"
              className="grow"
              value={ip}
              onChange={(e) => choose(e.target.value)}
            >
              <option value="">
                {view?.IPs.length ? "选择本机私网 IPv4 地址" : "暂无私网地址"}
              </option>
              {view?.IPs.map((x) => (
                <option key={x}>{x}</option>
              ))}
            </select>
            <button
              className="primary"
              disabled={busy || !view?.IPs.includes(ip)}
              onClick={() => run(() => api().StartSharing(ip))}
            >
              开启共享
            </button>
          </div>
        )}
      </article>
      <article className="runPanel">
        <h2>读取其他设备</h2>
        <small>
          无需开启本机共享。粘贴对方发来的邀请，配对后可核对两端的授权编号。退出应用后连接清除。
        </small>
        <div className="row">
          <input
            className="grow"
            type="password"
            autoComplete="off"
            placeholder="粘贴只读邀请"
            aria-label="只读邀请"
            value={raw}
            maxLength={8192}
            disabled={busy}
            onChange={(e) => paste(e.target.value)}
          />
          <button
            className="primary"
            disabled={!raw.trim() || busy}
            onClick={() =>
              run(async () => {
                await api().PairUsage(raw);
                paste("");
              }, "配对成功")
            }
          >
            配对
          </button>
        </div>
        {Object.entries(view?.Sources || {}).map(([id, address]) => (
          <div key={id} className="row">
            <span className="grow">
              {address} · {id.slice(0, 8)}
            </span>
            <button
              disabled={busy}
              onClick={() => run(() => api().ForgetDevice(id))}
            >
              移除连接
            </button>
          </div>
        ))}
      </article>
      {ids.length > 0 && <DeviceUsage key={ids.join()} />}
    </>
  );
}
