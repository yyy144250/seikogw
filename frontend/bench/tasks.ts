const tasks: Record<
  string,
  { title: string; question: string; explanation: string }
> = {
  "stream-format": {
    title: "流式响应 502",
    question: "只修正响应头大小写，能解决 502 吗？",
    explanation:
      "上游可能把有效的流标成 JSON，也可能漏掉响应类型。用同一组异常响应检查两份补丁，看它们能否保留有效流，同时识别真正的错误。",
  },
  "reasoning-effort": {
    title: "推理档位丢失",
    question: "写死 high 会漏掉哪些请求？",
    explanation:
      "协议回退时，写死 high 恰好满足高档请求，却会覆盖其他档位。对照检查明确指定、未指定和非法输入，确认转换保留原意。",
  },
  "stream-stop": {
    title: "输出截断误报",
    question: "HTTP 200 且流已结束，回答就完整了吗？",
    explanation:
      "Chat 达到长度上限后仍会发结束标记。只识别 length 会遗漏内容过滤、工具调用和 Messages 上限。用同一组流检查传输、计量与故障复查。",
  },
};
export const taskName = (id: string) => tasks[id]?.title ?? id;
export const taskQuestion = (id: string) => tasks[id]?.question ?? id;
export const taskExplanation = (id: string) => tasks[id]?.explanation;
export const patchName = (id: string) =>
  ({
    "length-only": "只识别 Chat 长度上限",
    partial: "仅兼容大小写",
    hardcoded: "写死 high",
    fixed: "完整修复",
  })[id] ?? id;
const scenarios: Record<string, string> = {
  "chat-stop": "Chat 正常结束，保留原始响应和用量",
  "chat-length": "Chat 达到长度上限，不能记为完整",
  "chat-filter": "识别 Chat 内容过滤",
  "chat-tools": "识别 Chat 工具调用请求",
  "chat-conflict": "Chat 结束原因冲突，保留不确定状态",
  "chat-cut": "Chat 缺失结束标记",
  "messages-limit": "识别 Messages 输出上限",
  "messages-tools": "识别 Messages 工具调用请求",
  "messages-context": "识别 Messages 上下文上限",
  "messages-stop": "Messages 正常结束",
  "responses-done": "Responses 明确完成",
  "responses-incomplete": "Responses 明确未完成",
  "responses-failed": "Responses 显式失败",
  "responses-conflict": "Responses 终止事件矛盾",
  "responses-cancel": "客户端取消与上游失败分开记录",
  "responses-cut": "Responses 未收到结束事件",
  recheck: "故障复查区分再次截断与正常结束",
  native: "原生 Responses 保留参数",
  auth: "401 鉴权失败时不回退",
  "TEXT/Event-Stream;_charset=UTF-8": "兼容大小写与字符集",
  "application/json": "识别误标为 JSON 的流",
  "#00": "识别缺失类型的流",
  "text/plain": "长流式响应保持完整",
  "text/html网页": "识别网页错误",
  "application/json参数": "返回参数错误 400",
  "application/json额度": "返回额度错误 429",
  "application/jsonJSON": "拒绝非流式 JSON",
  "text/plain格式异常": "拒绝损坏的流",
  为空: "识别空响应",
  absent: "未指定时不补默认值",
  summary: "仅有摘要时保留空档位",
  null: "空值不补档位",
  number: "拒绝数字档位",
  blank: "拒绝空白档位",
  malformed: "拒绝错误结构",
};
export function scenario(test: string) {
  const name = test.slice(test.indexOf("/") + 1);
  const match = name.match(/^(405|501)-(.+)$/);
  return match
    ? match[1] + " 回退 · " + (scenarios[match[2]] ?? "保留 " + match[2])
    : (scenarios[name] ?? name);
}
