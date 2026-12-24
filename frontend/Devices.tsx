import { ResourcePool } from "./ResourcePool";
import { DirectoryPicker } from "./DirectoryPicker";
import { peerInfo, peerGrant, demoModel } from "./remoteTask";
import { Network, RefreshCw } from "lucide-react";
import { DeviceUsage } from "./DeviceUsage";
import { useEffect, useState } from "react";
import { api } from "./desktop";
import type { DesktopUI } from "./useDesktop";

export type DeviceView = {
  ServiceID: string;
  Advertised: boolean;
  Persistent: boolean;
  Until: number;
  ResumeProblem: string;
  Reviews: Record<string, boolean>;
  Tasks: Record<string, boolean>;
  Requests: Record<string, string>;
  Address: string;
  IPs: string[];
  Granted: string[];
  Models: Record<string, string>;
  Expires: Record<string, number>;
  Remembered: Record<string, boolean>;
  Names: Record<string, string>;
  Sources: Record<string, string>;
};
export function Devices({
  copy,
  directory,
  state,
  sync,
  taskLink,
  openLinked,
  remote,
  nav,
  port,
}: DesktopUI) {
  const [nearby, found] = useState<string[]>([]),
    [device, chooseDevice] = useState("");
  const [limit, cap] = useState("30");
  const [models, pick] = useState<string[]>([]),
    [selected, select] = useState<Record<string, string>>({}),
    [purpose, choosePurpose] = useState("usage");
  const candidates = directory.filter(
    (m) =>
      m.ID.startsWith("api/") && m.ID.length <= 118 && m.Responses && !m.Hidden,
  );
  const unified = state?.Running && state.Route === -3;
  const [persist, keep] = useState(false);
  const [view, set] = useState<DeviceView>(),
    [ip, choose] = useState(""),
    [raw, paste] = useState(""),
    [busy, lock] = useState(false),
    [note, notify] = useState("");
  const [editing, edit] = useState(""),
    [alias, rename] = useState("");
  const focus = peerGrant(taskLink.model);
  useEffect(() => {
    if (focus && view?.Sources[focus])
      document
        .getElementById("grant-" + focus)
        ?.scrollIntoView({ block: "center" });
  }, [focus, !!view?.Sources[focus]]);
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
      if (msg) notify(msg);
    } catch (e) {
      notify(String(e));
    } finally {
      lock(false);
    }
  }
  const addr = view?.Address;
  const ids = Object.keys(view?.Sources || {})
    .filter((id) => !view?.Models[id] && !view?.Tasks[id])
    .sort();
  return (
    <>
      <ResourcePool
        directory={directory}
        remote={remote}
        openLinked={openLinked}
      />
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
          日期的用量摘要。任务邀请可查看全部进行中的任务名称、客户端、用量和进程状态。模型邀请只允许调用指定模型。仅向可信设备发送，每次生成会替换未使用的邀请，5
          分钟内有效。默认共享 24 小时，任务授权最长 24 小时且退出失效。
        </small>
        {addr && view && (
          <div className="row">
            <small className="grow">
              发现编号 {view.ServiceID} ·
              开启后同一局域网可看到服务编号和端口。退出后停止广播。
            </small>
            <button
              disabled={busy}
              aria-pressed={view.Advertised}
              onClick={() =>
                run(async () => {
                  await api().AdvertiseSharing(!view.Advertised);
                  set(await api().Devices());
                })
              }
            >
              {view.Advertised ? "停止广播" : "允许局域网发现"}
            </button>
          </div>
        )}
        {view?.ResumeProblem && (
          <small role="alert">{view.ResumeProblem}</small>
        )}
        {!addr && (
          <label className="row">
            <input
              type="checkbox"
              checked={persist}
              onChange={(e) => keep(e.target.checked)}
            />
            长期共享 30 天 ·
            正常退出时在本机明文保存共享凭证，重启恢复统计和模型授权。仅在可信私网开启。
          </label>
        )}
        {addr && view && (
          <small>
            {view.Persistent
              ? "长期共享 · 正常重启保留模型与统计授权"
              : "临时共享 · 退出失效"}{" "}
            · 到期 {new Date(view.Until * 1000).toLocaleString()}
          </small>
        )}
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
              <button
                disabled={busy}
                onClick={() =>
                  run(
                    async () => copy(await api().TaskInvitation()),
                    "已复制只读任务邀请",
                  )
                }
              >
                复制任务邀请
              </button>
            </div>
            <div className="row deviceLink">
              <small className="grow">
                首次验收可用模拟响应，无需配置供应商。另一台电脑选择「调用模型」配对。
              </small>
              <button
                disabled={busy}
                onClick={() =>
                  run(
                    async () => copy(await api().DemoInvitation()),
                    "已复制模拟邀请，5 分钟内在另一台电脑选择「调用模型」配对。",
                  )
                }
              >
                复制模拟邀请
              </button>
            </div>
            {!unified && (
              <div className="row">
                <small className="grow">
                  分享模型需要统一网关，只读统计不受影响。
                </small>
                {state?.Running ? (
                  <button onClick={() => nav(3)}>网关设置</button>
                ) : (
                  <button
                    disabled={busy || !candidates.length}
                    onClick={() =>
                      run(async () => {
                        await api().StartUnified(Number(port));
                        await sync();
                      })
                    }
                  >
                    启动统一网关
                  </button>
                )}
              </div>
            )}
            <div className="row">
              <label>
                授权总次数{" "}
                <input
                  style={{ width: 110 }}
                  type="number"
                  min={0}
                  max={100000000}
                  value={limit}
                  disabled={busy || !unified}
                  onChange={(e) => cap(e.target.value)}
                />
              </label>
              <DirectoryPicker
                name="授权模型"
                models={candidates}
                multiple
                value={models}
                disabled={!unified || busy}
                change={pick}
              />
              <button
                disabled={
                  busy ||
                  !unified ||
                  !limit ||
                  !Number.isSafeInteger(+limit) ||
                  +limit < 0 ||
                  +limit > 100000000 ||
                  !models.length ||
                  models.length > 32 ||
                  models.some((id) => !candidates.some((m) => m.ID === id))
                }
                onClick={() =>
                  run(
                    async () =>
                      copy(await api().LimitedInvitation(models, +limit)),
                    `已复制 ${models.length} 个模型的邀请，调用费用由本机账号承担。`,
                  )
                }
              >
                复制模型邀请
              </button>
            </div>
            <small>
              一次最多分享 32 个模型，整组撤销。模型调用会消耗本机 API
              额度。同一邀请的所有任务共用次数，失败也计入，0
              表示不限。停止统一网关会暂停转发，重启后有效授权可继续使用。
            </small>
            {view.Granted.map((id) => (
              <div key={id} className="row">
                <span className="grow">
                  {view.Models[id] === demoModel
                    ? "模拟验收"
                    : view.Models[id] ||
                      (view.Reviews[id]
                        ? "单次审查"
                        : view.Tasks[id]
                          ? "只读任务"
                          : "只读统计")}{" "}
                  · {id.slice(0, 8)} {view.Requests[id]}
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
              onClick={() =>
                run(() =>
                  persist
                    ? api().StartPersistentSharing(ip)
                    : api().StartSharing(ip),
                )
              }
            >
              开启共享
            </button>
          </div>
        )}
      </article>
      <article className="runPanel">
        <div className="row">
          <h2 className="grow">连接其他设备</h2>
          <button
            disabled={busy}
            onClick={() =>
              run(async () => {
                chooseDevice("");
                found([]);
                const ids = await api().NearbyShares();
                found(ids);
                if (!ids.length)
                  notify("未发现已广播的设备，仍可直接粘贴邀请。");
              })
            }
          >
            {busy ? "请稍候…" : "发现附近设备"}
          </button>
        </div>
        {!!nearby.length && (
          <select
            aria-label="核对发现编号"
            disabled={busy}
            value={device}
            onChange={(e) => chooseDevice(e.target.value)}
          >
            <option value="">
              发现 {nearby.length} 台 · 选择编号核对，或直接粘贴邀请
            </option>
            {nearby.map((id) => (
              <option key={id} value={id}>
                SeikoGW · {id}
              </option>
            ))}
          </select>
        )}
        <small>
          选择邀请的用途，配对后核对授权编号。配对模型时会向共享端提供随机设备编号用于统计。使用远端模型时，请求内容将发送给共享设备及其供应商。默认退出后清除。勾选「记住连接」会在本机明文保存连接凭证、备注和最多
          8 天的统计摘要，授权到期或共享端关闭后仍需重新配对。
        </small>
        <div className="row">
          <select
            value={purpose}
            aria-label="邀请用途"
            onChange={(e) => choosePurpose(e.target.value)}
            disabled={busy}
          >
            <option value="usage">只读统计</option>
            <option value="review">单次审查</option>
            <option value="tasks">只读任务</option>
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
                if (device) await api().VerifyNearby(raw, device);
                if (purpose === "model") await api().PairModel(raw);
                else if (purpose === "review") await api().PairReview(raw);
                else if (purpose === "tasks") await api().PairTasks(raw);
                else await api().PairUsage(raw);
                await sync();
                paste("");
                chooseDevice("");
              }, "配对成功")
            }
          >
            配对
          </button>
        </div>
        {Object.entries(view?.Sources || {}).map(([id, address]) => {
          const mid = view?.Models[id];
          const entries = directory.filter((m) => peerGrant(m.ID) === id);
          const entry =
            entries.find((m) => m.ID === (selected[id] || taskLink.model)) ||
            entries[0];
          const info = entry && peerInfo(entry.ID, directory, remote.statuses);
          const n = entry
            ? state?.Runs?.filter((r) => r.Model === entry.ID).length || 0
            : 0;
          return (
            <div
              className={"deviceLink" + (focus === id ? " focused" : "")}
              key={id}
              id={"grant-" + id}
            >
              <div className="row">
                <Network size={17} />
                <div className="grow">
                  <b>
                    {view?.Names[id] || "远端设备"} ·{" "}
                    {info?.demo
                      ? "模拟验收"
                      : entry?.Name ||
                        mid ||
                        (view?.Reviews[id]
                          ? "单次审查"
                          : view?.Tasks[id]
                            ? "只读任务"
                            : "只读统计")}
                  </b>
                  <small>
                    {address} · 授权 {id.slice(0, 8)}
                    {view?.Expires[id]
                      ? view.Expires[id] * 1000 <= Date.now()
                        ? " · 已到期，请重新配对"
                        : " · 有效至 " +
                          new Date(view.Expires[id] * 1000).toLocaleString()
                      : ""}
                  </small>
                </div>
                <button
                  className="bare"
                  disabled={busy}
                  onClick={() => {
                    edit(id);
                    rename(view?.Names[id] || "");
                  }}
                >
                  设备备注
                </button>
                {info && (
                  <span className={info.ready ? "runReady" : "runBlocked"}>
                    {entry?.Hidden ? "模型库已隐藏" : info.text}
                  </span>
                )}
                {info && (
                  <button
                    className="bare"
                    aria-label="重新检查远端网关"
                    onClick={remote.recheck}
                  >
                    <RefreshCw size={15} />
                  </button>
                )}
              </div>
              {entries.length > 1 && (
                <select
                  aria-label="切换授权模型"
                  value={entry.ID}
                  onChange={(e) =>
                    select({ ...selected, [id]: e.target.value })
                  }
                >
                  {entries.map((m) => (
                    <option key={m.ID} value={m.ID}>
                      {m.Upstream}
                    </option>
                  ))}
                </select>
              )}
              {editing === id && (
                <form
                  className="row"
                  onSubmit={(e) => {
                    e.preventDefault();
                    run(async () => {
                      await api().NameDevice(id, alias);
                      await sync();
                      edit("");
                    });
                  }}
                >
                  <input
                    autoFocus
                    className="grow"
                    aria-label="本机设备备注"
                    maxLength={32}
                    placeholder="例如 家里的 Mac mini"
                    value={alias}
                    disabled={busy}
                    onChange={(e) => rename(e.target.value)}
                  />
                  <button
                    type="button"
                    disabled={busy}
                    onClick={() => edit("")}
                  >
                    取消
                  </button>
                  <button type="submit" disabled={busy}>
                    {alias.trim() ? "保存备注" : "清除备注"}
                  </button>
                  <small>
                    仅在本机显示，同一共享地址的连接共用。记住连接时同时保存备注。
                  </small>
                </form>
              )}
              <div className="row">
                <small className="grow">
                  {info?.demo
                    ? "模拟验收 · 无需 API 密钥或 CLI"
                    : mid
                      ? "模型调用由共享端计费 · 检查连接不调用模型"
                      : view?.Tasks[id]
                        ? "在任务中心查看远端任务"
                        : "仅同步计量摘要"}
                </small>
                <label>
                  <input
                    type="checkbox"
                    disabled={busy}
                    checked={!!view?.Remembered[id]}
                    onChange={(e) => {
                      const on = e.target.checked;
                      run(() => api().RememberDevice(id, on));
                    }}
                  />{" "}
                  记住连接
                </label>
                {n > 0 && entry && (
                  <button onClick={() => openLinked(8, entry.ID, true)}>
                    查看任务 · {n}
                  </button>
                )}
                {entry?.Hidden ? (
                  <button onClick={() => nav(2)}>前往模型库</button>
                ) : (
                  mid && (
                    <button
                      disabled={busy || !info?.ready}
                      className="primary"
                      onClick={() => entry && openLinked(8, entry.ID)}
                    >
                      新建任务
                    </button>
                  )
                )}
                <button
                  disabled={
                    busy || state?.Runs?.some((r) => peerGrant(r.Model) === id)
                  }
                  title={n ? "请先结束使用该连接的任务" : undefined}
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
            </div>
          );
        })}
      </article>
      {ids.length > 0 && (
        <DeviceUsage key={ids.join()} names={view?.Names || {}} />
      )}
    </>
  );
}
