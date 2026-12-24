import { TaskReview } from "./ActivityPanel";
import { PeerTasks } from "./PeerTasks";
import { RunHistory } from "./RunHistory";
import { peerInfo, peerLabels, peerGrant, isDemo } from "./remoteTask";
import { Handoffs } from "./Handoffs";
import { useState } from "react";
import {
  SquareTerminal,
  Radio,
  Plus,
  CheckCircle2,
  AlertCircle,
} from "lucide-react";
import { api } from "./desktop";
import type { DesktopUI } from "./useDesktop";
import { choicesFor } from "./clientCapabilities";
import { DirectoryPicker } from "./DirectoryPicker";
import { taskNotice, budgetStatus, processStatus, callResult } from "./runBudget";

export function RunCenter(ui: DesktopUI) {
  const { state, busy, run, running, directory, nav } = ui;
  const demoDraft = !ui.taskLink.filter && isDemo(ui.taskLink.model);
  const [name, setName] = useState(demoDraft ? "跨设备验收" : ""),
    [client, select] = useState("codex"),
    [model, pick] = useState(ui.taskLink.filter ? "" : ui.taskLink.model);
  const [filter, filterBy] = useState(
    ui.taskLink.filter ? ui.taskLink.model : "",
  );
  const chosen = peerInfo(model, directory, ui.remote.statuses);
  const [count, limit] = useState(demoDraft ? "3" : ""),
    [money, budget] = useState(""),
    [closing, confirm] = useState("");
  const launchers = state?.Launchers || [],
    runs = state?.Runs || [];
  const [expanded, expand] = useState(
    ui.taskLink.create,
  );
  const creating = !runs.length || expanded;
  const visible = filter ? runs.filter((r) => r.Model === filter) : runs;
  const alerts = visible.filter(taskNotice);
  const protocol = launchers.find((l) => l.ID === client)?.Protocol;
  const allowed = new Set(choicesFor(directory, protocol || ""));
  const blocked = running && state?.Route !== -3;
  const creationHint = !name.trim()
    ? "请填写任务名称。"
    : !allowed.has(model)
      ? "请选择此客户端可用的模型。"
      : chosen && !chosen.ready
        ? "请先在设备共享中确认连接。"
        : !Number.isSafeInteger(+count) || +count < 0 || +count > 1_000_000_000
          ? "请求上限须为 0 到 10 亿之间的整数。"
          : !Number.isFinite(+money) || +money < 0
            ? "费用阈值须为非负数。"
            : "";
  function create() {
    run(
      async () => {
        if (chosen) {
          const status = await api().CheckRemoteModel(model);
          if (status !== "ready") {
            ui.remote.recheck();
            throw new Error(peerLabels[status]);
          }
        }
        if (!running) await api().StartUnified(Number(ui.port));
        await api().CreateRun(
          name.trim(),
          client,
          model,
          +count,
          chosen ? 0 : +money,
        );
        setName("");
        expand(false);
        pick("");
        limit("");
        budget("");
        filterBy("");
      },
      chosen?.demo
        ? "任务已创建，请点击下方「发送测试请求」"
        : "任务入口已创建，请打开终端或复制命令",
    );
  }
  return (
    <>
      {!!runs.length && (
        <div className="section runHead">
          <h2 className="grow">任务 · {visible.length}</h2>
          <button onClick={() => nav(4)}>全部用量</button>
          <button
            className={creating ? "" : "primary"}
            aria-expanded={creating}
            onClick={() => expand(!creating)}
          >
            {creating ? (
              "收起表单"
            ) : (
              <>
                <Plus />
                新建任务
              </>
            )}
          </button>
        </div>
      )}
      {creating && (
        <article className="runPanel">
          <div className="row">
            <h2 className="grow">新建独立任务</h2>
            {!chosen?.demo && (
              <div className="sources">
                {launchers.map((l) => (
                  <button
                    key={l.ID}
                    disabled={busy}
                    aria-pressed={client === l.ID}
                    onClick={() => {
                      select(l.ID);
                      pick("");
                    }}
                  >
                    {l.Name}
                  </button>
                ))}
              </div>
            )}
          </div>
          {blocked ? (
            <div className="row">
              <span className="grow">
                当前使用独立网关模式，请切换到统一网关。
              </span>
              <button onClick={() => nav(3)}>网关设置</button>
            </div>
          ) : !allowed.size ? (
            <div className="row">
              <span className="grow">暂无兼容模型</span>
              <button onClick={() => nav(2)}>查看模型库</button>
            </div>
          ) : (
            <>
              <div className="row">
                <input
                  disabled={busy}
                  className="grow"
                  maxLength={60}
                  aria-label="任务名称"
                  placeholder="任务名称，如重构登录模块"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                />
                <DirectoryPicker
                  disabled={busy}
                  name="任务"
                  models={directory.filter((m) => allowed.has(m.ID))}
                  value={model ? [model] : []}
                  change={(ids) => pick(ids[0] || "")}
                />
              </div>
              {chosen && (
                <div className="row deviceLink">
                  <div className="grow">
                    <b>{chosen.source}</b>
                    <small>
                      {chosen.demo
                        ? "仅发送固定测试内容，共享端直接返回模拟响应。"
                        : "工具在本机执行，模型请求发送到共享端并使用对方的 API 额度。"}
                    </small>
                  </div>
                  <span className={chosen.ready ? "runReady" : "runBlocked"}>
                    {chosen.text}
                  </span>
                  <button onClick={() => ui.openLinked(9, model)}>
                    管理连接
                  </button>
                </div>
              )}
              <div className="row">
                <label>
                  请求上限
                  <input
                    type="number"
                    min={0}
                    step={1}
                    disabled={busy}
                    value={count}
                    onChange={(e) => limit(e.target.value)}
                    placeholder="不限"
                  />
                </label>
                {!chosen && (
                  <label>
                    费用阈值 $
                    <input
                      type="number"
                      min={0}
                      step="any"
                      disabled={busy}
                      value={money}
                      onChange={(e) => budget(e.target.value)}
                      placeholder="不限"
                    />
                  </label>
                )}
                <button
                  className="primary"
                  disabled={busy || !!creationHint}
                  aria-describedby={creationHint ? "run-creation-hint" : undefined}
                  onClick={create}
                >
                  {running ? "创建任务" : "启动网关并创建"}
                </button>
              </div>
              {creationHint && <small id="run-creation-hint">{creationHint}</small>}
              {chosen ? (
                <small>远端任务仅支持请求上限，留空或 0 表示不限。</small>
              ) : (
                <small>
                  留空或 0
                  表示不限。费用按次结算，单次可能超出阈值。启用费用阈值后，同一任务串行放行，无法计价或发生重试时暂停。
                </small>
              )}
            </>
          )}
        </article>
      )}
      {filter && (
        <div className="runHint">
          <button onClick={() => filterBy("")}>
            清除设备筛选 · {peerGrant(filter).slice(0, 8)} ×
          </button>
        </div>
      )}
      {alerts.length > 0 && <div role="status" className="runHint">
        {alerts.map(r => <button key={r.Task.ID} onClick={() => document.getElementById("run-"+r.Task.ID)?.scrollIntoView({block:"center"})}>
          {r.Task.Name} · {taskNotice(r)}
        </button>)}
      </div>}
      {visible.map(
        ({
          ReviewState, ReviewResult, Process,
          CardActive,
          CardApplied,
          Task: t,
          Client,
          Model,
          Usage,
          Command,
          Paused,
          Started,
        }) => {
          const result = callResult(Usage);
          const status = budgetStatus(t, Paused);
          const info = peerInfo(Model, directory, ui.remote.statuses);
          return (
            <article id={"run-"+t.ID} key={t.ID} className="runPanel">
              <div className="row">
                {info?.demo ? <Radio /> : <SquareTerminal />}
                <div className="grow">
                  <b>{t.Name}</b>
                  <small>
                    {info?.demo
                      ? "模拟验收 · 无费用"
                      : Client + " · " + (info?.name || Model)}{" "}
                    · {new Date(Started).toLocaleTimeString()} ·{" "}
                    {t.ID.slice(0, 8)}
                  </small>
                </div>
                <TaskReview task={t} entry={{ Client, Model, Started, Used: t.Used }} providers={state?.Providers} />
                <span className={status.ready ? "runReady" : "runBlocked"}>
                  {status.ready ? "额度可用" : status.text}
                </span>
              </div>
              <div className="row runNumbers">
                {info && (
                  <>
                    <button
                      className="bare"
                      onClick={() => ui.openLinked(9, Model)}
                    >
                      {info.source} ↗
                    </button>
                    <span className={info.ready ? "runReady" : "runBlocked"}>
                      {info.text}
                    </span>
                  </>
                )}
                {!info?.demo && (
                  <>
                    <strong>终端 · {processStatus(Process)}</strong>
                    <details>
                      <summary>在其他工作区使用</summary>
                      <small>在同一台电脑上进入目标工作区，执行下方复制的命令。每个工作区或线程使用不同任务入口。发出一次请求后，在这里核对次数。命令仅在本机有效，请勿分享。</small>
                    </details>
                  </>
                )}
              </div>
              <div className="row runNumbers">
                <span>
                  已受理 {t.Used} / {t.Limit || "不限"} 次
                </span>
                {!info?.demo && (
                  <>
                    <span>
                      已报告 {(Usage.Input + Usage.Output).toLocaleString()}{" "}
                      Token
                    </span>
                    <span>
                      {info ? "由共享端计费" : "已计价 $" + t.Spent.toFixed(5)}
                      {t.USD > 0 ? " / $" + t.USD : ""}
                    </span>
                  </>
                )}
                {t.Limit > 0 && (
                  <progress
                    aria-label="已用请求数"
                    value={t.Used}
                    max={t.Limit}
                  />
                )}
              </div>
              <div className="row callResult" role="status">
                {result ? (
                  <>
                    <strong className={result.success ? "callOk" : "callError"}>
                      {result.success ? (
                        <CheckCircle2 size={16} />
                      ) : (
                        <AlertCircle size={16} />
                      )}
                      {result.label}
                    </strong>
                    <span>{result.elapsed}</span>
                    <span title="按有上游尝试且已结束的请求计算，本机拦截不计入">
                      成功率 {result.rate}（{Usage.Successes}/{Usage.Calls}）
                    </span>
                  </>
                ) : (
                  <span>
                    {info?.demo
                      ? "点击「发送测试请求」验证两台电脑之间的连接。"
                      : "尚无已完成的调用"}
                  </span>
                )}
              </div>
              <div className="row runActions">
                {closing === t.ID ? (
                  <>
                    <span className="grow">
                      撤销后此命令失效，已发出的请求继续结算。
                    </span>
                    <button onClick={() => confirm("")}>取消</button>
                    <button
                      disabled={busy}
                      onClick={() => run(() => api().EndRun(t.ID))}
                    >
                      确认结束
                    </button>
                  </>
                ) : (
                  <>
                    {info?.demo ? (
                      <button
                        className="primary"
                        disabled={busy || !status.ready || !info.ready}
                        onClick={() =>
                          run(
                            () => api().SendDemo(t.ID),
                            "已收到共享端模拟响应 · seiko-check-ok",
                          )
                        }
                      >
                        发送测试请求
                      </button>
                    ) : (
                      <>
                        {" "}
                        <button
                          disabled={
                            busy || !status.ready || (!!info && !info.ready)
                          }
                          onClick={() => run(() => api().OpenClient(t.ID))}
                        >
                          打开终端
                        </button>
                        <button
                          disabled={busy}
                          onClick={() =>
                            run(() => ui.copy(Command), "已复制任务命令")
                          }
                        >
                          复制命令
                        </button>
                      </>
                    )}
                    {Client === "codex" && t.Limit > 0 && !info && (
                      <details>
                        <summary>远端审查{ReviewState && " · "+ReviewState}</summary>
                        {ReviewResult && <pre style={{whiteSpace:"pre-wrap",overflowWrap:"anywhere"}}>{ReviewResult}</pre>}
                        <small>仅在本机当前任务中显示最近一次审查输出，最多 8 KiB。重新邀请会清空结果。</small>
                        <small>
                          先在设备共享中开启共享。选择本机仓库后，对方可以启动一次只读
                          Codex
                          审查，代码上下文将发送给当前模型并消耗额度。撤销会停止审查。
                        </small>
                        <button
                          disabled={busy}
                          onClick={() =>
                            run(
                              async () =>
                                ui.copy(await api().ReviewInvitation(t.ID)),
                              "已复制单次审查邀请",
                            )
                          }
                        >
                          选择仓库并复制邀请
                        </button>
                      </details>
                    )}
                    {t.Limit > 0 && (
                      <button
                        disabled={busy}
                        onClick={() =>
                          run(
                            () => api().ExtendRun(t.ID, t.Limit, 5),
                            "请求上限已增加 5 次",
                          )
                        }
                      >
                        追加 5 次
                      </button>
                    )}
                    {!info?.demo && t.Limit > 0 && (
                      <button
                        disabled={busy}
                        onClick={() =>
                          run(
                            async () => {
                              if (CardActive) {
                                await api().CloseTaskCard(t.ID);
                                return;
                              }
                              const link = await api().TaskCard(t.ID);
                              try {
                                await ui.copy(link);
                              } catch (e) {
                                await api().CloseTaskCard(t.ID);
                                throw e;
                              }
                            },
                            CardActive
                              ? "已关闭链接"
                              : "已复制 5 分钟链接，仅限本机或私有端口转发，可追加一次 5 次请求",
                          )
                        }
                      >
                        {CardActive
                          ? CardApplied
                            ? "已追加 · 关闭链接"
                            : "撤销手机链接"
                          : "复制手机链接"}
                      </button>
                    )}
                    <button
                      className="endRun"
                      disabled={busy}
                      onClick={() => confirm(t.ID)}
                    >
                      结束任务入口
                    </button>
                  </>
                )}
              </div>
            </article>
          );
        },
      )}
      {runs.some((r) => !isDemo(r.Model)) && (
        <>
          <small className="runHint">
            仅统计专属启动命令发出的请求。等待审批需执行端上报。手机链接需要私有隧道，持有者可在
            5 分钟内追加一次 5 次请求。
          </small>
          <Handoffs ui={ui} />
        </>
      )}
      <PeerTasks />
      <RunHistory providers={state?.Providers} key={runs.map((r) => r.Task.ID).join()} />
    </>
  );
}
