import type { Call } from "./history";

// Compare consecutive observed requests only. A pair can coincide in time;
// that is not evidence of a switch or a recovery.
export function sessionChanges(current: Call, prior?: Call) {
  const changes: string[] = [];
  const attempts = current.Wire?.Attempts;
  if (current.Generation === "tools" || current.Requested?.length)
    changes.push("模型请求工具调用");
  if (current.Tools?.length)
    changes.push("输入含 " + current.Tools.length + " 个工具结果");
  if (attempts?.some((a) => a.Fallback)) changes.push("协议回退");
  if (current.Attempts > 1) changes.push(current.Attempts + " 次上游尝试");
  if (
    !prior ||
    current.At <= prior.At ||
    prior.At + prior.DurationMS > current.At
  )
    return changes;
  if (current.Model !== prior.Model) changes.push("入口模型变化");
  if (current.Upstream && prior.Upstream && current.Upstream !== prior.Upstream)
    changes.push("出站模型变化");
  const a = current.Wire?.Inbound,
    b = prior.Wire?.Inbound;
  if (
    a &&
    b &&
    a !== b &&
    ![a, b].some((s) => ["unknown", "other"].includes(s))
  )
    changes.push("入口档位 " + b + " → " + a);
  if (current.Known && prior.Known && current.Input !== prior.Input)
    changes.push(
      "输入 " +
        (current.Input > prior.Input ? "+" : "") +
        (current.Input - prior.Input).toLocaleString() +
        " tok",
    );
  if (prior.Outcome === "failure" && current.Outcome === "success")
    changes.push("后续请求成功 · 原问题待核对");
  return changes;
}
