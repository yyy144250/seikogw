export const purposes = new Map([
  ["ordinary", "普通调用"],
  ["title", "会话标题"],
  ["description", "会话描述"],
  ["suggestion", "提示词建议"],
  ["safety", "建议安全检查"],
  ["approval", "审批检查"],
  ["review", "代码审查"],
  ["compact", "上下文压缩"],
  ["memory", "记忆整理"],
  ["subagent", "子 Agent"],
  ["unknown", "用途未知"],
]);
export const purposeName = (v?: string) => purposes.get(v || "") || "用途未知";
export function purposeEvidence(v?: string) {
  switch (v) {
    case "endpoint":
      return "请求了压缩接口";
    case "thread":
      return "客户端声明的会话来源";
    case "subagent":
      return "客户端声明的辅助类型";
    case "conflict":
      return "客户端标记冲突";
    default:
      return "没有可核实的用途标记";
  }
}
