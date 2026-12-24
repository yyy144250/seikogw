import type { Diff } from "./Compare";
import type { Call } from "../history";
export type Config = {
  mode: string;
  agent: string;
  agentVersion: string;
  model: string;
  route: string;
  order: string;
  parallel: number;
  requestLimit: number;
  timeoutSeconds: number;
  tasks: string[];
  repeats: number;
};
type Trace = {
  Requests:
    | {
        Model: string;
        Wire: NonNullable<Call["Wire"]>;
        Status: number;
        Attempts: number;
        Usage?: { Input: number; Output: number; Source: string };
      }[]
    | null;
  Truncated: boolean;
  Received: { Protocol: string; Model: string; Effort: string }[] | null;
};
export type Trial = {
  task: string;
  effort: string;
  repeat: number;
  id: string;
  base: string;
};
export type Result = {
  trial: Trial;
  state: string;
  generation: {
    id?: string;
    elapsedNs?: number;
    problem?: string;
    sha256?: string;
    trace?: Trace;
  };
  evaluation?: {
    id?: string;
    started: string;
    status: string;
    candidate: string;
    changed?: string[];
    elapsedNs: number;
    patchSha256: string;
    conditions: {
      toolchain: string;
      ruleRevision: number;
      rulesSha256: string;
    };
  };
};
export type Pair = {
  Task: string;
  Repeat: number;
  MediumID: string;
  HighID: string;
  Engineering: { diff?: Diff; reasons?: string[]; comparability: string };
  GenerationGaps: string[] | null;
  Metering: string;
};
export type Plan = {
  id: string;
  config: Config;
  trials: Trial[];
  requestBudget: number;
};
export type Report = {
  experiment: {
    identity?: number;
    started?: string;
    plan: Plan;
    results: Result[];
    elapsedNs: number;
  };
  summary: {
    Executed: number;
    Planned: number;
    Independent: number;
    Passed: number;
    Failed: number;
    Unverified: number;
    BuildFailed: number;
    Infrastructure: number;
    Environment: number;
    Canceled: number;
    Timeout: number;
    Review: number;
    Unstarted: number;
    EngineeringComparable: number;
    ReportedTokens: number | null;
    MissingUsage: number;
    Requests: number;
    Attempts: number;
    ExcludedTraces: number;
    Warnings: string[] | null;
    Issues: Record<string, string>;
    Pairs: Pair[];
    Groups: {
      Task: string;
      Effort: string;
      Passed: number;
      Planned: number;
      First: string;
    }[];
  };
};
export const mode: Record<string, string> = {
  mock: "固定补丁模拟",
  loopback: "本机回环模拟",
  synthetic: "合成差异验证",
  "codex-loopback": "真实 Codex CLI + 模拟上游",
};
export const status: Record<string, string> = {
  interrupted: "运行中断",
  planned: "未执行",
  preparing: "准备快照",
  generating: "生成中",
  evaluating: "验收中",
  completed: "通过",
  failed: "失败",
  unverified: "未核实",
  canceled: "已取消",
  timeout: "超时",
  awaiting_review: "待审阅",
  passed: "通过",
  environment_unavailable: "环境不可用",
  infrastructure_error: "基础设施异常",
  build_error: "构建失败",
  insufficient_evidence: "证据不足",
};
export const duration = (ns?: number) =>
  ns == null || ns < 0
    ? "未测量"
    : ns === 0
      ? "0 秒"
      : ns < 1e6
        ? "<1 毫秒"
        : ns < 1e9
          ? Math.round(ns / 1e6) + " 毫秒"
          : (ns / 1e9).toFixed(2) + " 秒";
export const reason = (s: string) =>
  s
    .split(" ")
    .map(
      (k) =>
        ({
          legacy_identity_unknown: "旧版未记录独立生成编号，仅核对工程行为",
          toolchain_drift: "重复实验之间工具链有变化",
          generation_identity: "生成编号缺失或重复",
          evaluation_identity: "验收身份不匹配",
          duplicated_evaluation: "重复验收记录",
          unexpected_files: "文件与补丁不符",
          protocol_path_differs: "请求路径不同",
          same_patch_inconsistent: "同一补丁检查结果不一致",
          no_wire_in_mock: "固定补丁不发送请求",
          no_requests: "未观察到请求",
          receiver_mismatch: "接收端参数不符",
          ingress_mismatch: "入口参数不符",
          request_evidence: "请求证据不完整",
          incomplete_trace: "追踪不完整",
          candidate_mismatch: "补丁不匹配",
          invalid_duration: "耗时异常",
          unverified_evaluation: "验收条件不完整",
          cli_version_mismatch: "CLI 版本不匹配",
          config_mismatch: "配置不符",
          missing_evaluation: "缺少验收",
          state_mismatch: "状态不一致",
          unexpected_receipt: "接收记录多余",
          protocol_mismatch: "协议不符",
          missing_receipt: "缺少接收记录",
          snapshot_unavailable: "快照不可用",
        })[k] ??
        status[k] ??
        k,
    )
    .join(" ");
export function started(r: Report) {
  return r.experiment.started
    ? new Date(r.experiment.started).toLocaleString()
    : "开始时间未知";
}

export function observation(
  expected: string,
  value?: string,
  converted = false,
) {
  if (!value || ["unknown", "other"].includes(value)) return "未观察到";
  if (value === "unset") return "参数缺失";
  if (value !== expected) return "参数变化";
  return converted ? "协议字段等价转换" : "保留";
}
