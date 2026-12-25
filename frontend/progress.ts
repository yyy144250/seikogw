export const stepLabels = {
  reply: "普通结束",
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
  if (a.Replies) return "后来有普通调用正常结束，回原对话核对回复";
  if (a.Tools) return "后来有普通调用提出工具请求，尚未看到普通回复结束";
  if (a.Ordinary) return "后来仍有普通调用，未确认正常结束";
  if (a.Unknown) return "有后续调用，用途证据不足，无法判断原对话进展";
  if (a.Auxiliary) return "只看到辅助调用，无法判断原对话进展";
  if (a.Overlapping) return "只看到同时进行的调用，无法判断后续进展";
  return "暂未看到同会话的后续调用";
}
