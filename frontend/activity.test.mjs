import { test } from "node:test";
import assert from "node:assert/strict";
import { measures, outcome, clientName, meteringSummary } from "./activity.ts";
test("collapsed usage only counts exits, including zero and partial usage", () => {
  const t = { Requests: 1, Known: 1, Input: 90, Output: 10, Priced: 0 };
  const summary = (Relayed, fields) => meteringSummary({ Relayed, Totals: { ...t, ...fields } });
  assert.deepEqual(summary(1), ["纯中转 1 条", "本机出口 100 Token", "暂无计价"]);
  assert.deepEqual(summary(2, { Requests: 0, Known: 0 }), ["纯中转 2 条", "用量在出口计入"]);
  assert.equal(summary(0, { Known: 0 })[0], "用量未上报");
  assert.equal(summary(0, { Requests: 2 })[0], "100 Token（部分）");
  assert.equal(summary(0, { Input: 0, Output: 0 })[0], "0 Token");
});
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

import { outcomeFilter, requestBadge } from "./activity.ts";
test("changing result filters preserves scope and the observed snapshot, dropping old offsets", () => {
  const source = { Offset: 60, Task: "task", From: 88, Outlet: true };
  const failed = outcomeFilter(source, "failure", 200);
  assert.deepEqual(failed, {
    ...source,
    Offset: 0,
    Outcome: "failure",
    Snapshot: 200,
  });
  assert.equal(outcomeFilter(failed, "", 500).Snapshot, 200);
  assert.equal(source.Offset, 60);
});
test("a badge separates the protocol status from the actual outcome", () => {
  assert.deepEqual(
    requestBadge({ Status: 200, Outcome: "failure", Generation: "truncated" }),
    { label: "已截断", tone: "bad", http: "HTTP 200" },
  );
  assert.equal(
    requestBadge({ Status: 200, Generation: "tools" }).label,
    "工具交接",
  );
  assert.equal(
    requestBadge({ Status: 499, Outcome: "canceled" }).tone,
    "neutral",
  );
  assert.equal(
    requestBadge({ Status: 0, Outcome: "unknown" }).http,
    "无状态码",
  );
  assert.equal(requestBadge({ Path: "local" }).http, "");
});
