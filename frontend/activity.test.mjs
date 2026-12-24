import { test } from "node:test";
import assert from "node:assert/strict";
import { measures, outcome, clientName } from "./activity.ts";
test("missing measurements, unknown clients and interrupted successes", () => {
  const t = {
    Known: 0,
    ReadReported: 0,
    WriteReported: 0,
    Priced: 0,
    Requests: 1,
    Subscription: 1,
  };
  assert.deepEqual(
    measures({ Count: 1, Successful: 0, Failures: 1, Totals: t }).map(
      (m) => m[1],
    ),
    ["1", "—", "—", "—"],
  );
  assert.equal(outcome({ Status: 200, Failure: "stream" }), "失败");
  assert.equal(clientName(""), "共享 / 未识别");
});
test("gateway outcome overrides a successful HTTP code", () => {
  for (const [Outcome, label] of Object.entries({
    failure: "失败",
    unknown: "未确认",
    canceled: "已取消",
    success: "成功",
  }))
    assert.equal(outcome({ Status: 200, Outcome }), label);
});
