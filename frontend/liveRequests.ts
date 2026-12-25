export type LiveCall = {
  ID: string;
  Purpose?: string;
  Client: string;
  Model: string;
  Upstream: string;
  SourceKind: string;
  Provider: number;
  Effort: string;
  Protocol: string;
  Stage: string;
  Attempts: number;
  At: number;
  FirstMS: number;
};
export type LiveSnapshot = {
  Calls: LiveCall[] | null;
  Total: number;
  LastID: string;
};
export function stage(c: Pick<LiveCall, "Stage" | "Attempts">) {
  switch (c.Stage) {
    case "selecting":
      return "选择线路";
    case "waiting":
      return c.Attempts > 1 ? "再次等待上游" : "等待上游";
    case "receiving":
      return "已收到响应头";
    case "content":
      return "已收到内容";
    default:
      return "状态未知";
  }
}
export function seconds(ms: number) {
  return (Math.max(0, ms) / 1000).toFixed(1) + " 秒";
}
