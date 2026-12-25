import { test } from "node:test";
import assert from "node:assert/strict";
import { stage, seconds } from "./liveRequests.ts";
test("a response header is not a first content delta or proof of completion", () => {
  assert.equal(stage({ Stage: "receiving", Attempts: 1 }), "已收到响应头");
  assert.equal(stage({ Stage: "content", Attempts: 1 }), "已收到内容");
  assert.equal(stage({ Stage: "waiting", Attempts: 2 }), "再次等待上游");
  assert.equal(stage({ Stage: "new", Attempts: 2 }), "状态未知");
  assert.equal(seconds(12398), "12.4 秒");
  assert.equal(seconds(-1), "0.0 秒");
});
