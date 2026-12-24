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

import { generationLabel, transportLabel } from "./activity.ts";
test("a clean stream end and a truncated answer are independent", () => {
  const r = {
    Status: 200,
    StreamEnd: "complete",
    Generation: "truncated",
    Outcome: "failure",
  };
  assert.equal(transportLabel(r), "已收到结束事件");
  assert.equal(outcome(r), "已截断");
  assert.equal(generationLabel(r.Generation), "达到输出上限");
  assert.equal(generationLabel("tools"), "请求调用工具");
  assert.equal(generationLabel(undefined), "未采集");
  assert.equal(outcome({ ...r, Outcome: "canceled" }), "已取消");
});
