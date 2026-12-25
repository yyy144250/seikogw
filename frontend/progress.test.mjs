import test from "node:test";
import assert from "node:assert/strict";
import { progressSummary } from "./progress.ts";

test("失败后的普通回复、工具与辅助活动分开，未知或重叠不能推断进展", () => {
  const summary = (Activity, changes) =>
    progressSummary("a", {
      Request: "a",
      Session: "s",
      Snapshot: 5,
      Activity,
      ...changes,
    });
  assert.match(summary({ Replies: 1, Failures: 2 }), /普通调用正常结束/);
  assert.match(summary({ Tools: 1 }), /工具/);
  assert.match(summary({ Ordinary: 1, Failures: 1 }), /未确认/);
  assert.match(summary({ Auxiliary: 1 }), /只看到辅助/);
  assert.match(summary({ Unknown: 1, Auxiliary: 1 }), /用途证据不足/);
  assert.match(summary({ Overlapping: 1 }), /同时进行/);
  assert.match(summary({}), /暂未/);
  assert.match(summary({}, { Session: "" }), /缺少/);
  assert.throws(() => summary({}, { Request: "b" }));
  assert.throws(() => summary({}, { Snapshot: 0 }));
});
