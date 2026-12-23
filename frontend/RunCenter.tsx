import { Handoffs } from "./Handoffs";
import { useState } from "react";
import { SquareTerminal } from "lucide-react";
import { api } from "./desktop";
import type { DesktopUI } from "./useDesktop";
import { choicesFor } from "./clientCapabilities";
import { DirectoryPicker } from "./DirectoryPicker";
import { budgetStatus, processStatus } from "./runBudget";

export function RunCenter(ui: DesktopUI) {
  const { state, busy, run, running, directory, nav } = ui;
  const [name, setName] = useState(""),
    [client, select] = useState("codex"),
    [model, pick] = useState("");
  const [count, limit] = useState(""),
    [money, budget] = useState(""),
    [closing, confirm] = useState("");
  const launchers = state?.Launchers || [],
    runs = state?.Runs || [];
  const protocol = launchers.find((l) => l.ID === client)?.Protocol;
  const allowed = new Set(choicesFor(directory, protocol || ""));
  const blocked = running && state?.Route !== -3;
  const valid =
    name.trim() &&
    allowed.has(model) &&
    Number.isSafeInteger(+count) &&
    +count >= 0 &&
    +count <= 1000000000 &&
    Number.isFinite(+money) &&
    +money >= 0;
  function create() {
    run(async () => {
      if (!running) await api().StartUnified(Number(ui.port));
      await api().CreateRun(name.trim(), client, model, +count, +money);
      setName("");
    }, "任务入口已创建，请打开终端或复制命令");
  }
  return (
    <>
      <article className="runPanel">
        <div className="row">
          <h2 className="grow">新建独立任务</h2>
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
              <button
                className="primary"
                disabled={busy || !valid}
                onClick={create}
              >
                {running ? "创建入口" : "启动网关并创建"}
              </button>
            </div>
            <small>
              留空或 0
              表示不限。费用按次结算，单次可能超出阈值。启用费用阈值后，同一任务串行放行，无法计价或发生重试时暂停。
            </small>
          </>
        )}
      </article>
      <Handoffs ui={ui} />
      <div className="section">
        <h2>任务入口 · {runs.length}</h2>
        <button onClick={() => nav(4)}>用量分析</button>
      </div>
      <small className="runHint">
        仅统计从专属命令发起的请求。进程状态来自专属启动器。等待审批需要执行端主动报告。手机链接仅支持本机或已有私有隧道，持有者可在
        5 分钟内追加一次 5
        次请求。停止网关会关闭所有入口，已记录的请求仍可在用量分析中查看。
      </small>
      {runs.map(
        ({
          Process,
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
          const status = budgetStatus(t, Paused);
          return (
            <article key={t.ID} className="runPanel">
              <div className="row">
                <SquareTerminal />
                <div className="grow">
                  <b>{t.Name}</b>
                  <small>
                    {Client} · {Model} ·{" "}
                    {new Date(Started).toLocaleTimeString()} ·{" "}
                    {t.ID.slice(0, 8)}
                  </small>
                </div>
                <span className={status.ready ? "runReady" : "runBlocked"}>
                  网关 · {status.text}
                </span>
              </div>
              <div className="row runNumbers">
                <strong>终端 · {processStatus(Process)}</strong>
              </div>
              <div className="row runNumbers">
                <span>
                  已受理 {t.Used} / {t.Limit || "不限"} 次
                </span>
                <span>
                  已报告 {(Usage.Input + Usage.Output).toLocaleString()} Token
                </span>
                <span>
                  已计价 ${t.Spent.toFixed(5)}
                  {t.USD > 0 ? " / $" + t.USD : ""}
                </span>
                {t.Limit > 0 && (
                  <progress
                    aria-label="已用请求数"
                    value={t.Used}
                    max={t.Limit}
                  />
                )}
              </div>
              <div className="row">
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
                    <button
                      disabled={busy || !status.ready}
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
                    {t.Limit > 0 && (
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
                      结束入口
                    </button>
                  </>
                )}
              </div>
            </article>
          );
        },
      )}
    </>
  );
}
