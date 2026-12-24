import { ResourcePool } from "./ResourcePool";
import { DirectoryPicker } from "./DirectoryPicker";
import { peerGrant } from "./remoteTask";
import {
  ArrowDownLeft,
  ArrowUpRight,
  Monitor,
  ChevronDown,
} from "lucide-react";
import { NameEditor, Issued, ProviderCard } from "./DeviceCards";
import { providers, invitationHint, type DeviceView } from "./deviceCenter";
import "./styles/devices.css";
import { DeviceUsage } from "./DeviceUsage";
import { useEffect, useState } from "react";
import { api } from "./desktop";
import type { DesktopUI } from "./useDesktop";

export type { DeviceView } from "./deviceCenter";
export function Devices(ui: DesktopUI) {
  const {
    copy,
    directory,
    state,
    sync,
    taskLink,
    openLinked,
    remote,
    nav,
    port,
  } = ui;
  const [panel, toggle] = useState<"share" | "connect" | "">("");
  const [section, switchTo] = useState("设备与授权");
  const [confirmStop, askStop] = useState(false);
  const [nearby, found] = useState<string[]>([]),
    [device, chooseDevice] = useState("");
  const [limit, cap] = useState("30");
  const [models, pick] = useState<string[]>([]),
    [purpose, choosePurpose] = useState("model");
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
      set(await api().Devices());
      if (msg) notify(msg);
    } catch (e) {
      notify(String(e));
    } finally {
      lock(false);
    }
  }
  if (!view)
    return (
      <article className="runPanel">
        <small role="status">{note || "正在读取本机设备…"}</small>
      </article>
    );
  const addr = view.Address;
  const grouped = providers(view);
  const peers = directory.filter((m) => peerGrant(m.ID));
  const common = { busy, run, view };
  function show(next: "share" | "connect") {
    if (panel === "connect") {
      paste("");
      chooseDevice("");
    }
    askStop(false);
    notify("");
    toggle(panel === next ? "" : next);
  }

  const ids = Object.keys(view?.Sources || {})
    .filter((id) => !view?.Models[id] && !view?.Tasks[id])
    .sort();
  return (
    <div className="deviceCenter">
      <article className="runPanel">
        <div className="row">
          <Monitor size={20} />
          <div className="grow">
            <h2>{view.LocalName || "本机"}</h2>
            <small>
              {addr ? "正在提供资源 · " + addr : "本机共享未开启"} ·{" "}
              {view.Granted.length} 项已发授权 · {grouped.length} 个远端来源
            </small>
          </div>
          <NameEditor id="local" {...common} />
        </div>
        <div className="devicePaths">
          <button
            disabled={busy}
            aria-expanded={panel === "share"}
            onClick={() => show("share")}
          >
            <ArrowUpRight />
            <span>
              共享本机资源
              <small>
                {addr ? "发出邀请或管理共享" : "让另一台电脑使用本机模型"}
              </small>
            </span>
            <ChevronDown />
          </button>
          <button
            disabled={busy}
            aria-expanded={panel === "connect"}
            onClick={() => show("connect")}
          >
            <ArrowDownLeft />
            <span>
              使用其他电脑的模型<small>粘贴邀请，也可配对用量与任务</small>
            </span>
            <ChevronDown />
          </button>
        </div>
        {note && <p role="status">{note}</p>}
        {view.ResumeProblem && <small role="alert">{view.ResumeProblem}</small>}
      </article>
      {panel === "share" && (
        <article className="runPanel">
          <div className="row">
            <h2 className="grow">共享本机资源</h2>
            <span className={addr ? "runReady" : "runNumbers"}>
              {addr || "未开启"}
            </span>
          </div>
          <small>
            {addr
              ? "私下发送邀请，对方在「使用其他电脑的模型」粘贴。每次仅最新邀请有效，5 分钟内可用一次。"
              : "在可信私网选择本机地址，开启后再决定共享内容。默认 24 小时，退出即失效。"}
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

          {!addr && (
            <label className="row">
              <input
                type="checkbox"
                checked={persist}
                disabled={busy}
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
                <small>
                  只读邀请提供 UTC
                  日用量摘要。任务邀请可见全部进行中的任务名称、客户端、用量和进程状态，最长
                  24 小时，退出失效。
                </small>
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
              {!candidates.length && (
                <small>
                  未找到可分享的本机 API 模型。请到模型库启用支持 Responses 的
                  API 模型，或先发送模拟邀请。
                </small>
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
                  disabled={!unified || busy || !candidates.length}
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
              <div className="row">
                {confirmStop && (
                  <>
                    <small>
                      将断开全部使用方并撤销所有邀请，恢复需要重新配对。
                    </small>
                    <button disabled={busy} onClick={() => askStop(false)}>
                      取消
                    </button>
                  </>
                )}
                <button
                  disabled={busy}
                  onClick={() =>
                    confirmStop
                      ? run(async () => {
                          await api().StopSharing();
                          askStop(false);
                          toggle("");
                        }, "共享已关闭，所有邀请和授权已失效")
                      : askStop(true)
                  }
                >
                  {confirmStop ? "确认关闭共享" : "关闭共享并撤销全部"}
                </button>
              </div>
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
      )}
      {panel === "connect" && (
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
            无需在本机开启共享。粘贴最新的一次性邀请并核对用途，旧版邀请请手选。配对模型会发送随机设备编号，调用时请求内容将发往对方设备及其供应商，请只连接可信设备。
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
              onChange={(e) => {
                const text = e.target.value;
                paste(text);
                const hint = invitationHint(text);
                if (hint) choosePurpose(hint);
              }}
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
                  paste("");
                  chooseDevice("");
                  toggle("");
                  switchTo("设备与授权");
                  await sync();
                }, "配对成功，请核对双方授权编号。")
              }
            >
              配对
            </button>
          </div>
        </article>
      )}
      <div className="sources deviceTabs">
        {["设备与授权", "远端模型", "用量与出口"].map((tab) => (
          <button
            key={tab}
            aria-pressed={section === tab}
            onClick={() => switchTo(tab)}
          >
            {tab}
            {tab === "远端模型" ? " · " + peers.length : ""}
          </button>
        ))}
      </div>
      {section === "设备与授权" && (
        <>
          {grouped.length === 0 && view.Granted.length === 0 && (
            <article className="runPanel">
              <h2>还没有配对设备</h2>
              <p>
                想用 Mac mini 的模型？在 Mac mini
                上选择「共享本机资源」，先复制模拟邀请。回到本机选择「使用其他电脑的模型」，配对后可在任务中心发送固定测试，不消耗模型额度。
              </p>
              <small>
                用量汇总需要另配只读邀请。局域网发现可选，默认不广播。
              </small>
            </article>
          )}
          {grouped.length > 0 && (
            <>
              <h2>提供资源给我的设备 · {grouped.length}</h2>
              {grouped.map((group) => (
                <ProviderCard
                  key={view.Details[group[0]].ServiceID}
                  ui={ui}
                  ids={group}
                  {...common}
                />
              ))}
            </>
          )}
          {view.Granted.length > 0 && (
            <article className="runPanel">
              <h2>本机已发授权 · {view.Granted.length}</h2>
              <small>
                同一电脑可有多条授权。通过授权编号核对使用方。最近连接含状态检查，只有受理次数表示模型请求，不能证明模型已完成。
              </small>
              {view.Granted.map((id) => (
                <Issued key={id} id={id} {...common} unified={!!unified} />
              ))}
            </article>
          )}
          {(grouped.length > 0 || view.Granted.length > 0) && (
            <small>
              近期在线或近期有连接表示过去两分钟内有通信。没有新记录时显示未知，休眠、断网或共享关闭都会影响连接。
            </small>
          )}
        </>
      )}
      {section === "远端模型" &&
        (peers.length ? (
          <ResourcePool
            directory={directory}
            remote={remote}
            openLinked={openLinked}
          />
        ) : (
          <article className="runPanel">
            <h2>还没有远端模型</h2>
            <small>
              只读用量和任务授权不包含模型。请在对方电脑创建模拟或模型邀请后配对。
            </small>
            <div>
              <button onClick={() => toggle("connect")}>粘贴邀请</button>
            </div>
          </article>
        ))}
      {section === "用量与出口" && (
        <DeviceUsage
          key={ids.join()}
          names={view.Names}
          localName={view.LocalName}
        />
      )}
    </div>
  );
}
