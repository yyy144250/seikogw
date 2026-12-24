import { useState } from "react";
import { nextStep } from "./deviceCenter";
import type { DesktopUI } from "./useDesktop";
import { peerGrant, peerLabels, isDemo } from "./remoteTask";
export function ResourcePool({
  directory,
  remote,
  openLinked,
}: Pick<DesktopUI, "directory" | "remote" | "openLinked">) {
  const [q, search] = useState("");
  const [only, filter] = useState(false);
  const models = directory.filter((m) => peerGrant(m.ID));
  if (!models.length) return null;
  const ready = (m: (typeof models)[number]) =>
    !m.Hidden && remote.statuses[m.ID] === "ready";
  const rows = models.filter(
    (m) =>
      (!only || ready(m)) &&
      [m.Name, m.Source.Label, m.ID]
        .join(" ")
        .toLowerCase()
        .includes(q.trim().toLowerCase()),
  );
  return (
    <article className="runPanel">
      <div className="row">
        <h2 className="grow">跨设备资源池</h2>
        <span className="runNumbers">
          {models.filter(ready).length} / {models.length} 条线路就绪
        </span>
        <button onClick={remote.recheck}>重新检查</button>
      </div>
      <small>
        只检查已配对的远端网关。耗时包含本机与共享端的状态检查，不代表模型响应速度。检查不消耗调用次数。
      </small>
      <div className="row">
        <input
          className="grow"
          placeholder="搜索设备、模型或授权编号"
          aria-label="筛选远端模型"
          value={q}
          onChange={(e) => search(e.target.value)}
        />
        <label className="row">
          <input
            type="checkbox"
            checked={only}
            onChange={(e) => filter(e.target.checked)}
          />
          仅看就绪
        </label>
      </div>
      <div style={{ maxHeight: 340, overflow: "auto" }}>
        {!rows.length && <p>没有符合条件的线路。</p>}
        {rows.map((m) => {
          const c = remote.checks[m.ID];
          return (
            <div key={m.ID} className="row deviceLink">
              <div className="grow">
                <b>
                  {m.Name}
                  {isDemo(m.ID) ? " · 模拟验收" : ""}
                </b>
                <small>
                  {m.Source.Label} ·{" "}
                  {isDemo(m.ID)
                    ? "模拟验收，无费用"
                    : "通过该远端设备连接供应商"}
                </small>
                {m.Hidden ? (
                  <small>到模型库重新显示此模型。</small>
                ) : (
                  c && nextStep(c.status) && <small>{nextStep(c.status)}</small>
                )}
              </div>
              <div>
                <span className={ready(m) ? "runReady" : "runBlocked"}>
                  {m.Hidden
                    ? "模型库已隐藏"
                    : peerLabels[c?.status ?? "checking"]}
                </span>
                {c && (
                  <small>
                    {new Date(c.at).toLocaleTimeString()}
                    {[
                      "ready",
                      "paused",
                      "suspended",
                      "exhausted",
                      "unavailable",
                    ].includes(c.status)
                      ? " · " + c.ms + " ms"
                      : ""}
                  </small>
                )}
              </div>
              <button disabled={!ready(m)} onClick={() => openLinked(8, m.ID)}>
                新建任务
              </button>
            </div>
          );
        })}
      </div>
    </article>
  );
}
