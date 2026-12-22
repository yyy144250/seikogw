import test from "node:test";
import assert from "node:assert/strict";
import { identityLabel, periodName } from "./subscription.ts";
test("登录身份、密钥和未登录分开显示", () => {
  const s = { Identity: { Type: "chatgpt", Email: "demo@example.org" } };
  assert.equal(identityLabel(s, false), "demo@example.org");
  assert.ok(!identityLabel(s, true).includes("example"));
  assert.equal(
    identityLabel({ Identity: { Type: "apiKey" } }, false),
    "API Key 登录",
  );
  assert.equal(identityLabel({ Identity: null }, true), "未登录");
});
test("额度窗口使用接口时长", () => {
  assert.equal(periodName(300), "5 小时");
  assert.equal(periodName(10080), "7 天");
  assert.equal(periodName(15), "15 分钟");
  assert.equal(periodName(0, "主窗口"), "主窗口");
});
