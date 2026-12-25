export const stepLabels = {
  reply: "正常结束",
  tools: "提出工具调用",
  failure: "失败或受限",
  canceled: "取消",
  unconfirmed: "未确认结束",
};

type Step = {
  ID: string;
  At: number;
  Status: number;
  State: keyof typeof stepLabels;
  Purpose: string;
};

export type ProgressReport = {
  Request: string;
  Session: string;
  Snapshot: number;
  Activity: {
    Ordinary: number;
    Auxiliary: number;
    Unknown: number;
    UnknownReplies: number;
    UnknownTools: number;
    Overlapping: number;
    Replies: number;
    Tools: number;
    Failures: number;
    Canceled: number;
    Unconfirmed: number;
    Steps: Step[] | null;
  };
};

export function progressSummary(id: string, report: ProgressReport) {
  if (report.Request !== id || !id || !(report.Snapshot > 0))
    throw new Error("请求已变化，请重新核对");
  if (!report.Session) return "缺少可靠的会话关联，无法判断后续进展";
  const a = report.Activity;
  if (a.Replies || a.Tools || a.Ordinary) {
    const seen = [
      a.Replies && a.Replies + " 次回复正常结束",
      a.Tools && a.Tools + " 次提出工具请求",
      a.Failures && a.Failures + " 次失败或受限",
      a.Canceled && a.Canceled + " 次取消",
      a.Unconfirmed && a.Unconfirmed + " 次未确认结束",
    ]
      .filter(Boolean)
      .join("，");
    const calls = a.Steps?.filter((s) => s.Purpose === "ordinary") ?? [];
    const latest = calls.at(-1);
    const tail =
      latest && calls.length > 1 && calls.at(-2)?.At !== latest.At
        ? "。最近发起的一次" + stepLabels[latest.State]
        : "";
    return "原对话还有请求，" + seen + tail;
  }
  if (a.UnknownReplies || a.UnknownTools) {
    const seen = [a.UnknownReplies && "正常结束", a.UnknownTools && "工具请求"]
      .filter(Boolean)
      .join("和");
    return "后续看到" + seen + "，但用途未知，需回原对话核对";
  }
  if (a.Unknown) return "有后续调用，用途证据不足，无法判断原对话进展";
  if (a.Auxiliary) return "只看到辅助调用，无法判断原对话进展";
  if (a.Overlapping) return "只看到同时进行的调用，无法判断后续进展";
  return "暂未看到同会话的后续调用";
}
