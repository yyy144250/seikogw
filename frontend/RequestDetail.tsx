import { SessionLink } from "./SessionLink";
import { purposeName, purposeEvidence } from "./purpose";
import { EnvironmentCheck } from "./Baselines";
import { isDemo } from "./remoteTask";
import { useState } from "react";
import { FollowUp } from "./FollowUp";
import { Advice } from "./Advice";
import { Panel } from "./Panel";
import {
  clientName,
  outcome,
  fmt,
  usd,
  generationLabel,
  transportLabel,
} from "./activity";
import { WireTrace } from "./WireTrace";
import { auditSignals } from "./anomaly";
import { buckets } from "./contextShape";
import type { Call } from "./history";
import { Disclosure } from "./Disclosure";
import { RequestProject } from "./RequestProject";
import { FileCode2 } from "lucide-react";
export function RequestDetail({
  row: r,
  secondary = false,
  provider,
  taskAction,
  close,
  session,
}: {
  row: Call;
  secondary?: boolean;
  provider?: string;
  taskAction?: React.ReactNode;
  close: () => void;
  session?: (q: string) => void;
}) {
  const [later, show] = useState<Call>();
  const demo = isDemo(r.Model);
  const local = r.Path === "local";
  const sub = r.Provider === -2 || r.SourceKind === "subscription";
  const source = local
    ? "本地快照"
    : sub
      ? r.Client === "codex-login"
        ? r.CodexBuiltin
          ? "Codex 内置入口 · OpenAI 官方"
          : "Codex 当前登录 · OpenAI 官方"
        : "ChatGPT 订阅"
      : provider ||
        (r.Provider
          ? "供应商 #" + r.Provider
          : r.Attempts
            ? "来源未知"
            : "未选定上游");
  const price = r.RelayOnly
    ? "远端计量"
    : sub
      ? "订阅 · 不折算费用"
      : r.Priced && r.Known && !local
        ? usd(r.Cost)
        : "未计价";
  const fallback = r.Wire?.Attempts?.some((a) => a.Fallback);
  return (
    <Panel title={local ? "本地用量快照" : "请求详情"} close={close}>
      <div className="requestStory">
        <div className="row">
          <b className="grow">
            {demo
              ? "模拟自检 · 仅验证设备连接"
              : local
                ? source
                : clientName(r.Client)}{" "}
            · {new Date(r.At).toLocaleString()}
          </b>
          {!local && (
            <strong
              className={
                r.Outcome === "failure" || outcome(r) === "失败" ? "bad" : ""
              }
            >
              {outcome(r)} {r.Status ? " · 网关 " + r.Status : ""}
            </strong>
          )}
        </div>
        {!local && (
          <div>
            <div className="deliverySteps" aria-label="回复交付情况">
              <div>
                <small>上游连接</small>
                <b>
                  {r.Wire?.Attempts?.at(-1)?.Status
                    ? "HTTP " + r.Wire.Attempts.at(-1)?.Status
                    : r.Attempts
                      ? "未记录"
                      : "未发出"}
                </b>
              </div>
              <div>
                <small>协议结束</small>
                <b>{transportLabel(r)}</b>
              </div>
              <div data-result={r.Outcome}>
                <small>生成原因</small>
                <b>{generationLabel(r.Generation)}</b>
              </div>
            </div>
            <small className="deliveryNote">
              {r.Generation === "tools"
                ? "只观察到模型请求调用工具，执行结果请回客户端查看。"
                : r.StreamEnd === "missing"
                  ? "未看到结束事件，无法确认回复完整。"
                  : !r.Generation
                    ? "此记录没有明确的生成原因。协议结束无法证明任务已交付。"
                    : "生成原因来自上游报告。实际任务结果请在客户端核对。"}
            </small>
          </div>
        )}
        {!local && <Advice row={r} />}
        {!local && !demo && !secondary && (
          <FollowUp key={r.ID} row={r} open={show} />
        )}
        {later && (
          <RequestDetail secondary row={later} close={() => show(undefined)} />
        )}
        {r.Failure && <p className="bad">{r.Failure}</p>}
        {!local && !demo && !r.RelayOnly && <EnvironmentCheck key={r.ID} row={r} />}
        {r.LauncherRevision && (
          <small>
            启动器版本 {r.LauncherRevision.slice(0, 8)} · 预期入口{" "}
            {r.ExpectedModel} ·{" "}
            {r.Model === r.ExpectedModel ? "入口一致" : "入口模型不同"}
            。目标模型可由路由映射。出站档位仅代表网关发出的参数。
          </small>
        )}
        <div className="routeLine">
          <div>
            <small>请求模型</small>
            <b>{r.Model || "未知"}</b>
          </div>
          {!local && (
            <>
              <div>
                <small>最终目标模型</small>
                <b>{r.Upstream || "未记录"}</b>
              </div>
              <div>
                <small>
                  来源
                  {r.AccountRef ? " · 账号 " + r.AccountRef.slice(0, 8) : ""}
                </small>
                <b>{source}</b>
              </div>
            </>
          )}
        </div>
        {!local && (
          <small>
            {r.Path}
            {r.StreamRequested === undefined
              ? ""
              : r.StreamRequested
                ? "（请求流式）"
                : "（请求非流式）"}
            {r.Protocol && r.Protocol !== r.Path ? " → " + r.Protocol : ""} ·{" "}
            {r.Attempts} 次尝试{fallback ? " · 含协议回退" : ""} · 总耗时{" "}
            {r.DurationMS.toFixed(1)} ms · 首段{" "}
            {r.FirstMS ? r.FirstMS.toFixed(1) + " ms" : "未记录"}
          </small>
        )}
        {!local && !demo && <RequestProject key={r.ID} row={r} />}
        {r.Task?.ID && (
          <div className="row">
            <small className="grow">
              任务 · {r.Task.Name} · {r.Task.ID.slice(0, 8)}
            </small>
            {taskAction}
          </div>
        )}
        {!local &&
          (r.Wire?.Attempts?.length ? (
            <WireTrace wire={r.Wire} expanded />
          ) : (
            <small>
              {r.Attempts ? "缺少逐次请求路径" : "没有上游尝试记录"}
            </small>
          ))}
        {!local && r.Audit?.Reported && (
          <small>
            响应中有模型标识，仅保留核对结果。无法确认上游内部实际使用的模型。
          </small>
        )}
        {!!r.Route?.length && (
          <details>
            <summary>路由候选与状态</summary>
            {r.Route.map((v, i) => (
              <p key={i}>
                {i + 1}. {v.Model} · 账号 {v.Account.slice(0, 8)} · 优先级{" "}
                {v.Priority} · 权重 {v.Weight} ·{" "}
                {v.Status ? "HTTP " + v.Status : "未收到响应"}
              </p>
            ))}
          </details>
        )}

        <h2>
          计量 · {r.Known ? fmt(r.Input + r.Output) + " Token" : "未上报 Token"}{" "}
          · {price}
        </h2>
        {!!r.Audit?.TextTokens && (
          <p>
            本地纯文本参考 {fmt(r.Audit.TextTokens)} Token ·
            o200k_base，不含消息包装和隐藏指令
          </p>
        )}
        {r.Audit &&
          auditSignals(r.Audit).map((signal) => (
            <p key={signal} className="bad">
              上游待核对 · {signal}
            </p>
          ))}
        {r.Known && (
          <div className="numbers breakdown">
            <div>
              输入<b>{fmt(r.Input)}</b>
            </div>
            <div>
              缓存读取
              <b>
                {r.CacheReported || r.Cached > 0 ? fmt(r.Cached) : "未报告"}
              </b>
            </div>
            <div>
              缓存写入
              <b>{r.CacheWrite == null ? "未报告" : fmt(r.CacheWrite)}</b>
            </div>
            <div>
              缓存占比
              <b>
                {r.Input && (r.CacheReported || r.Cached > 0)
                  ? ((100 * r.Cached) / r.Input).toFixed(2) + "%"
                  : "—"}
              </b>
            </div>
            <div>
              其余输入
              <b>
                {fmt(Math.max(0, r.Input - r.Cached - (r.CacheWrite ?? 0)))}
              </b>
            </div>
            <div>
              输出<b>{fmt(r.Output)}</b>
            </div>
            <div>
              其中推理
              <b>
                {r.ReasoningReported || r.Reasoning > 0
                  ? fmt(r.Reasoning)
                  : "未报告"}
              </b>
            </div>
          </div>
        )}

        {r.Known && (
          <small>
            缓存计入输入，推理计入输出。
            {!sub && r.Priced && !r.RelayOnly && r.Price
              ? "估算依据（美元 / 百万 Token） · 普通输入 " +
                r.Price.Input +
                " · 缓存读取 " +
                r.Price.Cache +
                " · 输出 " +
                r.Price.Output
              : ""}
          </small>
        )}
        {!!r.OmittedTools && (
          <strong className="bad">
            转换省略 {r.OmittedTools} 个不兼容的可选工具。
          </strong>
        )}
        {!!r.Requested?.length && (
          <p>模型请求调用 · {r.Requested.map((t) => t.Name).join("、")}</p>
        )}
        {!!r.Tools?.length && (
          <p>
            上下文中的工具结果 {r.Tools.length} 条 ·{" "}
            {r.Tools.map((t) => t.Name + " (" + t.Bytes + " B)").join("，")}
          </p>
        )}
        {r.Alert && <p className="bad">{r.Alert}</p>}
        {r.Growth !== 0 && (
          <p>
            相对上次输入 {r.Growth > 0 ? "+" : ""}
            {fmt(r.Growth)} Token
          </p>
        )}
        {r.Repeats > 0 && (
          <p>疑似重复执行 {r.Repeats} 次，检查是否反复读取未变化的内容。</p>
        )}

        {!local && (
          <small>
            请求用途 · {purposeName(r.Purpose)} ·{" "}
            {purposeEvidence(r.PurposeSource)}
          </small>
        )}
        <Disclosure icon={FileCode2} title="技术详情" meta="请求编号与结构">
          <small>请求 ID · {r.ID}</small>
          {r.Client === "codex-login" && (
            <small>
              Codex
              后台建议和自动重试也会发起请求。可按会话摘要核对，调用次数不等于发送消息数。
            </small>
          )}
          {r.Session && <small>会话摘要 · {r.Session}</small>}
          {r.Inbound && (
            <>
              <small>JSON 字节数 · 入口 → 协议适配后，非最终发包大小</small>
              {(Object.keys(buckets) as (keyof typeof buckets)[]).map((k) => (
                <p key={k}>
                  {buckets[k]} · {r.Inbound?.[k] ?? "—"} →{" "}
                  {r.Adapted?.[k] ?? "—"}
                </p>
              ))}
            </>
          )}
        </Disclosure>
        {!local && !demo && !r.RelayOnly && <SessionLink id={r.ID} />}
        {session && r.Session && (
          <button
            onClick={() => {
              close();
              session(r.Session);
            }}
          >
            查看本页同一会话
          </button>
        )}
      </div>
    </Panel>
  );
}
