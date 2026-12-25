import test from "node:test";
import assert from "node:assert/strict";
import { sessionChanges } from "./sessionChanges.ts";
const prev = {
  At: 1,
  DurationMS: 5,
  Model: "g",
  Input: 20,
  Known: true,
  Wire: { Inbound: "high" },
  Outcome: "failure",
};
const current = {
  ...prev,
  At: 9,
  Wire: { Inbound: "low", Attempts: [{}, { Fallback: true }] },
  Input: 0,
  Attempts: 2,
  Tools: [{}],
  Outcome: "success",
};
test("请求时间线不把后续成功解释为恢复，不将工具交接说成完成", () => {
  assert.deepEqual(sessionChanges(current, prev), [
    "输入含 1 个工具结果",
    "协议回退",
    "2 次上游尝试",
    "入口档位 high → low",
    "输入 -20 tok",
    "后续请求成功 · 原问题待核对",
  ]);
  assert.deepEqual(
    sessionChanges({ ...current, At: 3 }, prev),
    sessionChanges(current),
  );
  assert.deepEqual(
    sessionChanges(
      {
        ...prev,
        Known: false,
        Generation: "tools",
        At: 11,
        Wire: { Inbound: "unknown" },
      },
      current,
    ),
    ["模型请求工具调用"],
  );
});
