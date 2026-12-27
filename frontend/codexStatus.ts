import type { api } from "./desktop";

export type CodexPreview = Awaited<
  ReturnType<ReturnType<typeof api>["CodexPreview"]>
>;

// Last 只在请求结束后写入。没有记录时，无法区分还未发送和正在处理。
export function codexStatus(
  preview: CodexPreview | undefined,
  running: boolean,
  sameAddress: boolean,
) {
  if (!preview) return { configuration: "检查配置中…" };
  if (!preview.Connected) return { configuration: "未接入" };
  if (preview.Conflict) return { configuration: "检测到外部更改，已保护配置" };
  if (!sameAddress)
    return { configuration: "端口已变更，请恢复原端口或重新接入" };
  if (!running) return { configuration: "配置已保留，网关未启动" };
  if (!preview.Current) return { configuration: "网关已重启，请恢复接入" };

  const last = preview.Last;
  const configuration = "已配置";
  if (!last) {
    const action =
      preview.Separate || preview.Switched
        ? "切换到 SeikoGW，新建对话并发送消息"
        : preview.Builtin
          ? "在原 OpenAI 对话或新对话中发送消息"
          : "新建对话并发送消息";
    return {
      configuration,
      request: "等待记录",
      result: "待确认",
      hint: "保存工作并重开 Codex，" + action + "。请求结束后自动更新。",
    };
  }
  const canceled = last.Outcome === "canceled";
  const failed =
    !canceled && (last.Outcome === "failure" || last.Status >= 400);
  const result = canceled
    ? "已取消"
    : failed
      ? "响应异常"
      : last.Outcome === "success"
        ? "响应完成"
        : "未确认完成";
  return {
    configuration,
    request: "已收到",
    result: result + (last.Status ? " · HTTP " + last.Status : ""),
    failed,
    last,
  };
}
