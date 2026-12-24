import { useState } from "react";
import { Laptop, Network, RefreshCw } from "lucide-react";
import { api } from "./desktop";
import { demoModel, peerGrant, peerLabels } from "./remoteTask";
import {
  connection,
  nextStep,
  quota,
  timeLabel,
  type DeviceView,
} from "./deviceCenter";
import type { DesktopUI } from "./useDesktop";

type Props = {
  view: DeviceView;
  busy: boolean;
  run: (action: () => Promise<void>, message?: string) => Promise<void>;
};

export function NameEditor({
  id,
  view,
  busy,
  run,
  refresh,
}: Props & { id: string; refresh?: () => Promise<void> }) {
  const [draft, edit] = useState<string>();
  const guest = id.startsWith("guest/");
  const local = id === "local";
  if (draft === undefined)
    return (
      <button
        className="bare"
        disabled={busy}
        onClick={() =>
          edit(
            local ? view.LocalName : view.Names[guest ? id.slice(6) : id] || "",
          )
        }
      >
        {local ? "本机名称" : guest ? "备注使用方" : "设备备注"}
      </button>
    );
  return (
    <form
      className="row deviceEdit"
      onSubmit={(event) => {
        event.preventDefault();
        run(async () => {
          await api().NameDevice(id, draft);
          edit(undefined);
          if (refresh) await refresh();
        });
      }}
    >
      <input
        className="grow"
        maxLength={32}
        autoFocus
        value={draft}
        aria-label="自定义设备名"
        placeholder="例如 家里的 Mac mini"
        disabled={busy}
        onKeyDown={(e) => {
          if (e.key === "Escape") edit(undefined);
        }}
        onChange={(e) => edit(e.target.value)}
      />
      <button type="button" disabled={busy} onClick={() => edit(undefined)}>
        取消
      </button>
      <button type="submit" disabled={busy}>
        {draft.trim() ? "保存" : "清除"}
      </button>
      <small>
        只在本机显示。
        {guest
          ? "备注仅在本次共享期间保留。"
          : local
            ? "不会随邀请发送。"
            : "同一共享服务共用备注，记住连接后随连接保存。"}
      </small>
    </form>
  );
}

function scopeName(view: DeviceView, id: string) {
  return view.Models[id] === demoModel
    ? "模拟验收"
    : view.Models[id]
      ? "调用模型"
      : view.Reviews[id]
        ? "单次审查"
        : view.Tasks[id]
          ? "只读任务"
          : "只读用量";
}

function GrantFacts({
  view,
  id,
  issued = false,
}: {
  view: DeviceView;
  id: string;
  issued?: boolean;
}) {
  const d = view.Details[id],
    expires = view.Expires[id];
  const status = connection(d, expires, Date.now(), issued);
  const labels = [
    ["授权编号", id.slice(0, 8)],
    ["配对时间", timeLabel(d.PairedAt)],
    ["最近连接", timeLabel(d.SeenAt)],
    ["有效期至", expires ? timeLabel(expires * 1000) : "未知"],
  ];
  if (d.Models?.length) labels.push(["整组次数", quota(d)]);
  if (issued && d.Models?.length)
    labels.push(["最近受理", timeLabel(d.LastCall)]);
  if (!issued && !view.Models[id] && !view.Tasks[id])
    labels.push(["最近同步", timeLabel(d.SyncedAt)]);
  return (
    <>
      <div className="row">
        <b className="grow">
          {scopeName(view, id)}
          {d.Models?.length ? " · " + d.Models.length + " 个模型" : ""}
        </b>
        <span
          className={
            ["近期在线", "近期有连接", "连接已恢复"].includes(status)
              ? "runReady"
              : "runBlocked"
          }
        >
          {status}
        </span>
      </div>
      <dl className="deviceFacts">
        {labels.map(([k, v]) => (
          <div key={k}>
            <dt>{k}</dt>
            <dd>{v}</dd>
          </div>
        ))}
      </dl>
      {["已到期", "授权已失效"].includes(status) && (
        <small>{nextStep("revoked")}</small>
      )}
      {!issued && d.FailedAt > 0 && (
        <small>
          上次连接失败 · {timeLabel(d.FailedAt)}。{nextStep("offline")}
        </small>
      )}
    </>
  );
}

export function Issued({
  view,
  id,
  run,
  busy,
  unified,
}: Props & { id: string; unified: boolean }) {
  const d = view.Details[id],
    isModel = !!d.Models?.length;
  const [confirm, ask] = useState(false);
  const from = d.Origin
    ? "发起设备 · " + d.Origin.slice(0, 8)
    : "使用方 · " + id.slice(0, 8);
  return (
    <div className="deviceLink">
      <div className="row">
        <Laptop size={18} />
        <strong className="grow">{view.Names[id] || from} → 本机</strong>
        <NameEditor id={"guest/" + id} view={view} busy={busy} run={run} />
      </div>
      <GrantFacts id={id} view={view} issued />
      {isModel && (
        <>
          <div className="deviceModels">
            {d.Models!.map((mid) => (
              <code key={mid}>{mid}</code>
            ))}
          </div>
          <small>
            {view.Models[id] === demoModel
              ? "固定模拟响应，不连接供应商。"
              : "本机是出口，调用消耗本机 API 额度。"}
            {d.Paused
              ? "已暂停受理新请求，已受理的请求继续。"
              : d.Limit > 0 && (d.Used ?? 0) >= d.Limit
                ? "授权次数已用尽，需新建邀请。"
                : !unified && view.Models[id] !== demoModel
                  ? "统一网关未运行，启动后可继续使用。"
                  : ""}
          </small>
        </>
      )}
      <div className="row">
        {isModel && (
          <button
            disabled={busy}
            onClick={() =>
              run(
                () => api().PauseDevice(id, !d.Paused),
                d.Paused
                  ? "已恢复该授权，次数不重置。"
                  : "此授权已暂停，已受理的请求继续。",
              )
            }
          >
            {d.Paused ? "恢复授权" : "暂停授权"}
          </button>
        )}
        {confirm && (
          <>
            <small>撤销会中断此授权的在途请求，恢复需要重新配对。</small>
            <button disabled={busy} onClick={() => ask(false)}>
              取消
            </button>
          </>
        )}
        <button
          disabled={busy}
          onClick={() =>
            confirm
              ? run(
                  () => api().RevokeDevice(id),
                  "已撤销此授权，对方需要重新配对。",
                )
              : ask(true)
          }
        >
          {confirm ? "确认撤销" : "撤销"}
        </button>
      </div>
    </div>
  );
}

export function ProviderCard({
  ids,
  view,
  busy,
  run,
  ui,
}: Props & { ids: string[]; ui: DesktopUI }) {
  const { remote, directory, taskLink, state, openLinked, nav, sync } = ui;
  const focus = peerGrant(taskLink.model);
  const main = ids[0];
  const name = view.Names[main] || view.Sources[main];
  const models = ids.flatMap((id) => view.Details[id].Models ?? []);
  const last = Math.max(...ids.map((id) => view.Details[id].SyncedAt));
  return (
    <article className="runPanel">
      <div className="row">
        <Network size={18} />
        <div className="grow">
          <h2>{name}</h2>
          <small>
            {view.Sources[main]} · {ids.length} 项授权 · {models.length}{" "}
            条模型线路
          </small>
        </div>
        <NameEditor
          id={main}
          view={view}
          busy={busy}
          run={run}
          refresh={sync}
        />
        {models.length > 0 && (
          <button onClick={remote.recheck}>
            <RefreshCw size={15} />
            检查线路
          </button>
        )}
      </div>
      {!!models.length && (
        <small>
          本机发起 → {name}{" "}
          提供模型。真实模型由对方连接供应商并计费。检查线路不会调用模型。
        </small>
      )}
      {last > 0 && <small>最近一次用量同步 · {timeLabel(last)}</small>}
      {ids.map((id) => {
        const d = view.Details[id];
        const entries = directory.filter((m) => peerGrant(m.ID) === id);
        const jobs =
          state?.Runs?.filter((r) => peerGrant(r.Model) === id) ?? [];
        return (
          <div
            className={"deviceLink" + (focus === id ? " focused" : "")}
            key={id}
            id={"grant-" + id}
          >
            <GrantFacts view={view} id={id} />
            {d.Models?.map((mid) => {
              const model = "peer/" + id + "/" + mid;
              const entry = entries.find((m) => m.ID === model);
              const check = remote.checks[model];
              const status =
                d.Revoked ||
                (view.Expires[id] > 0 && view.Expires[id] * 1000 <= Date.now())
                  ? "revoked"
                  : d.FailedAt > 0
                    ? "offline"
                    : (check?.status ?? "checking");
              const hidden = entry?.Hidden;
              const n = jobs.filter((r) => r.Model === model).length;
              return (
                <div className="row deviceRoute" key={mid}>
                  <div className="grow">
                    <b>{entry?.Name || mid}</b>
                    <small>
                      {mid === demoModel ? "模拟验收 · 无费用" : mid}
                    </small>
                    <small>
                      {hidden
                        ? "已在本机模型库隐藏"
                        : !entry
                          ? "本机目录尚未加载，请刷新目录。"
                          : nextStep(status)}
                    </small>
                  </div>
                  <span
                    className={
                      status === "ready" && !hidden ? "runReady" : "runBlocked"
                    }
                  >
                    {hidden ? "已隐藏" : peerLabels[status]}
                  </span>
                  {n > 0 && (
                    <button onClick={() => openLinked(8, model, true)}>
                      查看任务 · {n}
                    </button>
                  )}
                  {hidden ? (
                    <button onClick={() => nav(2)}>模型库</button>
                  ) : (
                    status === "ready" &&
                    entry && (
                      <button
                        disabled={busy}
                        onClick={() => openLinked(8, model)}
                      >
                        新建任务
                      </button>
                    )
                  )}
                </div>
              );
            })}
            {!d.Models?.length && (
              <small>
                {view.Reviews[id]
                  ? "只允许启动或停止已授权的一次审查。"
                  : view.Tasks[id]
                    ? "仅查看远端进行中的任务摘要。"
                    : "仅同步计量摘要，离线时保留上次数据。"}
              </small>
            )}
            <div className="row">
              <label className="grow">
                <input
                  type="checkbox"
                  disabled={busy}
                  checked={!!view.Remembered[id]}
                  onChange={(e) => {
                    const on = e.target.checked;
                    run(() => api().RememberDevice(id, on));
                  }}
                />
                记住连接
              </label>
              {view.Tasks[id] && (
                <button onClick={() => nav(8)}>前往任务中心</button>
              )}
              {jobs.length === 0 ? (
                <button
                  disabled={busy}
                  onClick={() =>
                    run(async () => {
                      await api().ForgetDevice(id);
                      await sync();
                    }, "本机已移除连接和离线摘要。对方仍需在提供端撤销授权。")
                  }
                >
                  移除连接
                </button>
              ) : (
                <small>请先结束此连接的任务，再移除连接。</small>
              )}
            </div>
          </div>
        );
      })}
      <small>
        记住连接会在本机明文保存连接凭证、备注和最多 8
        天用量摘要。移除只清除本机连接，撤销需由提供方操作。
      </small>
    </article>
  );
}
