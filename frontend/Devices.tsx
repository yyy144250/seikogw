import { DeviceUsage } from "./DeviceUsage";
import { useEffect, useState } from "react";
import { api } from "./desktop";
import type { DesktopUI } from "./useDesktop";

export type DeviceView = {
  Address: string;
  IPs: string[];
  Granted: string[];
  Models: Record<string, string>;
  Sources: Record<string, string>;
};
export function Devices({ copy, directory, state, sync }: DesktopUI) {
  const [model, pick] = useState(""),
    [purpose, choosePurpose] = useState("usage");
  const candidates = directory.filter(
    (m) =>
      m.ID.startsWith("api/") && m.ID.length <= 118 && m.Responses && !m.Hidden,
  );
  const unified = state?.Running && state.Route === -3;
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
  const ids = Object.keys(view?.Sources || {})
    .filter((id) => !view?.Models[id])
    .sort();
  return (
    <>
      {note && <p role="status">{note}</p>}
      <article className="runPanel">
        <div className="row">
          <h2 className="grow">共享本机资源</h2>
          <span className={addr ? "runReady" : "runNumbers"}>
            {addr || "未开启"}
          </span>
        </div>
        <small>
          只读邀请可查询各 UTC
          日期的用量摘要。模型邀请只允许调用指定模型。仅向可信设备发送，每次生成会替换未使用的邀请，5
          分钟内有效。共享最长 24 小时，退出后需重新配对。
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
            <div className="row">
              <select
                className="grow"
                aria-label="授权模型"
                value={model}
                disabled={!unified || busy}
                onChange={(e) => pick(e.target.value)}
              >
                <option value="">
                  {!unified ? "请先启动统一网关" : "选择本机 API 模型"}
                </option>
                {candidates.map((m) => (
                  <option key={m.ID} value={m.ID}>
                    {m.Source.Label} · {m.Name}
                  </option>
                ))}
              </select>
              <button
                disabled={
                  busy || !unified || !candidates.some((m) => m.ID === model)
                }
                onClick={() =>
                  run(
                    async () => copy(await api().ModelInvitation(model)),
                    "已复制单模型邀请，调用费用由本机账号承担。",
                  )
                }
              >
                复制模型邀请
              </button>
            </div>
            <small>
              模型调用会消耗本机 API
              额度，未设置次数上限。停止统一网关会暂停转发，重启后有效授权可继续使用。
            </small>
            {view.Granted.map((id) => (
              <div key={id} className="row">
                <span className="grow">
                  {view.Models[id] || "只读统计"} · {id.slice(0, 8)}
                </span>
                <button
                  disabled={busy}
                  onClick={() =>
                    run(() => api().RevokeDevice(id), "已撤销此授权。")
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
        <h2>连接其他设备</h2>
        <small>
          选择邀请的用途，配对后核对授权编号。使用远端模型时，请求内容将发送给共享设备及其供应商。退出后连接清除。
        </small>
        <div className="row">
          <select
            value={purpose}
            aria-label="邀请用途"
            onChange={(e) => choosePurpose(e.target.value)}
            disabled={busy}
          >
            <option value="usage">只读统计</option>
            <option value="model">调用模型</option>
          </select>
          <input
            className="grow"
            type="password"
            autoComplete="off"
            placeholder="粘贴一次性邀请"
            aria-label="一次性邀请"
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
                if (purpose === "model") await api().PairModel(raw);
                else await api().PairUsage(raw);
                await sync();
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
              {address} · {id.slice(0, 8)} · {view?.Models[id] || "只读统计"}
            </span>
            <button
              disabled={busy}
              onClick={() =>
                run(async () => {
                  await api().ForgetDevice(id);
                  await sync();
                })
              }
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
