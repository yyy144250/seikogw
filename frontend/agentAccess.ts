export type Access = {
  Enabled: boolean;
  Clients: number;
  Calls: number;
  LastCall: number;
  Amounts: boolean;
  Codex: string;
  Claude: string;
};

export function configText(view: Access, client: "Codex" | "Claude Code") {
  return client === "Codex" ? view.Codex : view.Claude;
}

export function connection(v: Access) {
  if (!v.Enabled) return "";
  const count = v.Clients ? v.Clients + " 个本机连接" : "当前无连接";
  const calls = v.Calls
    ? "本次已收到 " +
      v.Calls +
      " 次调用 · 最近 " +
      new Date(v.LastCall).toLocaleString()
    : "尚未收到工具调用";
  return count + " · " + calls;
}

export const questions = [
  "请调用 SeikoGW 的 today_usage 和 today_sessions，今天用量主要花在哪？标出缺少计量的部分。",
  "请调用 SeikoGW 的 today_sessions，找出今天用量最高且有优化线索的会话，再用它的 ref 调用 session_review。区分今天与完整会话，给出一条下次能试的做法和复查指标。证据不足就说明，不估算节省金额。",
  "请调用 SeikoGW 的 today_sessions，选今天用量最高的会话，用同一连接的 ref 调用 session_review。分别看 today_context 和 session_context。先说覆盖了几次请求。哪部分最大？从 adjacent_json_changes 看有多少对相邻请求可以比较，哪部分增长最多？缺少记录或并列时请说明，别猜测具体请求。给一个可以复查的小改动。字节数不能直接换算成 Token 或金额。",
  "请用 SeikoGW 的 today_sessions 找一段有 advice 的会话，用同一连接的 ref 调用 session_review。分开看当天和整段会话。增长是持续、回落还是证据不足？重复携带不等于重复执行。给我一个能立即尝试的改动和一个复查指标，没证据就直说。不要修改设置。",
  "请调用 SeikoGW 的 recent_failures，找到最近一次 502，再用它的 ref 调用 failure_progress。原对话后来有普通回复吗？证据不足请直说。",
];

export function connectionHint(v: Access) {
  if (!v.Enabled) return "";
  if (!v.Clients)
    return v.Calls
      ? "本次连接已结束，下次使用时由客户端重新连接。"
      : "请在客户端连接 SeikoGW。若连接失败，请核对配置中的应用路径。";
  return v.Calls ? "" : "在已有对话中试试下方问题，确认客户端允许调用工具。";
}
