import type { Call } from "./history";

type Target =
  | "providers"
  | "accounts"
  | "gateway"
  | "tasks"
  | "health"
  | "routes"
  | "models"
  | "clients"
  | "usage";
export type Issue = { title: string; hint: string; target: Target };
function observation(r: Call) {
  const wire = r.Wire;
  const attempts = wire?.Attempts;
  if (
    !wire ||
    wire.Truncated ||
    !attempts?.length ||
    attempts.length !== r.Attempts
  )
    return;
  return attempts.at(-1);
}
const known = (s?: string) => !!s && !["other", "unknown"].includes(s);
export function issue(r: Call): Issue | undefined {
  const last = observation(r);
  const status = last?.Status;
  const problem = (title: string, hint: string, target: Target): Issue => ({
    title,
    hint,
    target,
  });
  if (r.Status === 499 || r.Outcome === "canceled")
    return problem("请求中断", "检查客户端是否取消或断开了连接。", "clients");
  if (r.Problem) {
    const { Code, Title, Hint } = r.Problem;
    const target: Target =
      Code === "auth" || Code === "limit"
        ? "accounts"
        : Code === "endpoint" || Code === "unsupported"
          ? "providers"
          : "health";
    return problem(Title, Hint, target);
  }
  if (r.Generation === "context_limit")
    return problem("上下文已满", "缩短历史输入，或开启新会话。", "clients");
  if (r.Generation === "conflict")
    return problem("结束证据冲突", "核对上游协议与结束事件。", "health");
  if (r.Generation === "truncated")
    return problem(
      "输出被截断",
      "检查客户端的输出上限。可拆分长任务，或请客户端从中断处继续。",
      "clients",
    );
  if (r.Generation === "refused")
    return problem(
      "模型拒绝回答",
      "在客户端查看拒绝原因，并核对请求内容。",
      "clients",
    );
  if (r.Generation === "filtered")
    return problem(
      "上游过滤了内容",
      "核对上游返回说明和供应商的内容要求。",
      "providers",
    );
  if (r.Generation === "unknown")
    return problem(
      "生成原因待核实",
      "结束信号不足或互相矛盾，请核对原客户端中的回复。",
      "clients",
    );
  if (r.StreamEnd === "failed" || r.StreamEnd === "incomplete")
    return problem(
      r.StreamEnd === "failed" ? "流内错误" : "生成未完成",
      "请核对错误标签、输出限制和上游状态。",
      "health",
    );
  if (r.Outcome === "unknown" && r.StreamRequested)
    return problem(
      "流式完成未确认",
      "请检查连接是否中断、上游接口是否兼容。",
      "health",
    );
  if (r.Failure || r.Status >= 400) {
    if (status === 401 || status === 403)
      return problem(
        "上游拒绝授权 · " + status,
        "核对当前账号授权、密钥状态和模型权限。",
        r.Provider === -2 ? "accounts" : "providers",
      );
    if (status === 429)
      return problem(
        "上游限流或额度不足 · 429",
        "查看账号额度和限流提示，等待限制解除后再使用。",
        "accounts",
      );
    if (r.Status === 429 && !r.Attempts)
      return r.Task?.ID
        ? problem("请求在本机受限", "先检查任务次数、预算及模型定价。", "tasks")
        : problem(
            "请求在本机受限",
            "核对网关限额，未记录上游尝试。",
            "gateway",
          );
    if (/事件流|流式|有效事件/.test(r.Failure || ""))
      return problem(
        "流式响应异常",
        "对照请求路径，检查目标接口的流式格式和网络连接。",
        "health",
      );
    if (status === 405 || status === 501)
      return problem(
        "上游未接受当前协议",
        "核对接口路径和供应商协议配置。",
        "providers",
      );
    if (!r.Attempts && r.Status === 503)
      return problem(
        "未选到可用线路",
        "检查模型是否启用、线路是否冷却。",
        "models",
      );
    if (status && status >= 500)
      return problem(
        "上游服务异常 · " + status,
        "查看该来源的失败分布和可用状态。",
        "health",
      );
    return problem(
      "请求失败 · " + (r.Status || "状态未知"),
      "先查看逐次尝试，再核对网关状态和目标协议。",
      "gateway",
    );
  }
  if (r.Status < 200 || r.Status >= 300) return;
  if (
    r.Wire &&
    known(r.Wire.Inbound) &&
    r.Wire.Inbound !== "unset" &&
    r.Wire.Attempts?.some(
      (a) => !a.Relay && known(a.Effort) && a.Effort !== r.Wire!.Inbound,
    )
  )
    return problem(
      "出站推理档位与入口不同",
      "核对每次协议转换的出站字段，无法据此判断实际计算量。",
      "routes",
    );
  if (r.Audit?.Different || r.Audit?.Changed)
    return problem(
      "返回模型标识待核对",
      "对照别名与模型映射，名称差异无法证明替换。",
      "models",
    );
  if (r.Audit?.Invalid || r.Audit?.TotalMismatch || r.Audit?.TextGap)
    return problem(
      "计量数据待核对",
      "展开用量证据，核对供应商账单和计量口径。",
      "usage",
    );
}

// Use the latest observation only. Do not infer recovery from a different
// identity, protocol, stream mode or an incomplete trace.
function scope(r: Call) {
  return JSON.stringify([
    r.Client,
    r.LauncherRevision,
    r.ExpectedModel,
    r.Task?.ID,
    r.OriginDevice,
    r.Provider,
    r.AccountRef,
    r.Model,
    r.Upstream,
    r.Path,
    r.Protocol,
    r.StreamRequested,
    r.Wire?.Inbound,
  ]);
}
function comparable(r: Call) {
  const last = observation(r);
  return !!(
    (r.Task?.ID || (r.LauncherRevision && r.ExpectedModel === r.Model)) &&
    r.Client &&
    r.AccountRef &&
    r.Provider &&
    r.Model &&
    r.Upstream &&
    r.Path &&
    r.Protocol &&
    r.StreamRequested === false &&
    r.StreamEnd === "none" &&
    r.Outcome !== "canceled" &&
    r.Outcome !== "unknown" &&
    last?.Status &&
    !last.Relay &&
    known(r.Wire?.Inbound) &&
    last.Effort === r.Wire?.Inbound &&
    r.Attempts === 1
  );
}
export function recentIssues(rows: Call[]) {
  const ordered = [...rows].sort((a, b) => b.At - a.At);
  const groups = new Map<
    string,
    { row: Call; info: Issue; count: number; success?: Call }
  >();
  for (const row of ordered) {
    const info = issue(row);
    if (!info) continue;
    const key = scope(row) + info.title;
    const prev = groups.get(key);
    if (prev) {
      prev.count++;
      continue;
    }
    const latest = ordered.find((x) => scope(x) === scope(row));
    const success =
      latest &&
      comparable(row) &&
      comparable(latest) &&
      latest.At > row.At + row.DurationMS &&
      latest.Status >= 200 &&
      latest.Status < 300 &&
      observation(latest)!.Status === latest.Status &&
      !issue(latest) &&
      latest.Generation !== "tools" &&
      (!row.Generation || !!latest.Generation) &&
      row.Status >= 400 &&
      [401, 403, 429, 500, 502, 503, 504].includes(observation(row)!.Status)
        ? latest
        : undefined;
    groups.set(key, { row, info, count: 1, success });
  }
  return [...groups.values()].sort(
    (a, b) => Number(!!a.success) - Number(!!b.success),
  );
}

// Strength describes evidence for one symptom. It does not validate the
// upstream identity, answer quality or recovery of the original account.
export function diagnosticSummary(r: Call) {
  const last = observation(r);
  const direct = "直接记录",
    partial = "证据有限",
    unknown = "证据不足";
  const issueInfo = issue(r);
  const describe = (
    title: string,
    strength: string,
    hint: string,
    target?: Target,
  ) => ({ title, strength, hint, target });
  if (r.Problem && issueInfo && r.Outcome === "failure")
    return describe(
      issueInfo.title,
      r.Problem.Stage,
      issueInfo.hint,
      issueInfo.target,
    );
  if (r.Outcome === "unknown" && r.StreamEnd === "missing")
    return describe(
      "回复流缺少结束事件",
      partial,
      "对照客户端收到的最后一段，核对连接是否提前结束。",
      "health",
    );
  if (r.Outcome === "failure" && r.Generation === "failed")
    return describe(
      "上游报告生成失败",
      direct,
      "对照协议结束状态和上游最后一次响应。",
      "health",
    );
  if (r.Outcome === "success" && r.OmittedTools)
    return describe(
      "适配时省略了工具",
      direct,
      "核对客户端需要的工具和目标协议支持的能力。",
      "routes",
    );
  if (issueInfo) {
    const weak =
      r.Outcome === "unknown" ||
      r.Generation === "conflict" ||
      issueInfo.target === "models" ||
      issueInfo.target === "usage" ||
      (issueInfo.target === "routes" && !last);
    return describe(
      issueInfo.title,
      weak ? partial : direct,
      issueInfo.hint,
      issueInfo.target,
    );
  }
  if (!r.StreamEnd || !r.Outcome)
    return describe(
      "旧记录缺少结束证据",
      unknown,
      "请从原入口正常使用后核对新的请求记录。",
    );
  if (r.Outcome !== "success")
    return describe(
      "请求结束状态未核实",
      unknown,
      "请核对协议结束事件和客户端收到的内容。",
    );
  if (last && !last.Relay && r.Wire?.Attempts?.some((a) => a.Fallback))
    return describe(
      "协议回退后已完成",
      direct,
      "展开逐次尝试，核对最初协议是否受支持。",
      "routes",
    );
  if (r.Generation === "tools")
    return describe(
      "模型请求调用工具",
      direct,
      "请回到客户端核对工具执行结果。",
    );
  return describe("本次响应已完成", direct, "请在客户端核对实际任务结果。");
}
