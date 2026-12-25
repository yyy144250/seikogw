import test from "node:test";
import assert from "node:assert/strict";
import { sessionDuration, sessionTitle } from "./sessionCenter.ts";
test("会话时长不把缺失视为零，跨天使用累计小时", () => {
  assert.equal(sessionDuration(10, 10), "时长未知");
  assert.equal(sessionDuration(10, 11), "< 1 秒");
  assert.equal(sessionDuration(1, 90000001), "25 小时 0 分");
  assert.equal(sessionTitle({ Name: "自定义", Key: "id" }), "自定义");
  assert.equal(sessionTitle({ Name: "", Key: "abc123abc" }), "会话 abc123ab");
});
