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
import { quotaHint } from "./subscription.ts";
test("额度提示识别双窗口、低余额、过期和未知值", () => {
  const s = {
    Identity: { Type: "chatgpt" },
    At: 1000,
    Limits: {
      Primary: { UsedPercent: 0, WindowDurationMins: 300 },
      Secondary: { UsedPercent: 90, WindowDurationMins: 10080, ResetsAt: 50 },
    },
  };
  assert.match(quotaHint(s, 1001), /5 小时 剩余 100% · 7 天 剩余 10%.*手动/);
  assert.match(quotaHint(s, 50000), /过期/);
  s.Limits = null;
  assert.match(quotaHint(s, 1001), /未知/);
  assert.match(quotaHint(s, 901000), /过期/);
  s.Identity.Type = "apiKey";
  assert.equal(quotaHint(s, 1001), "");
});

import { quotaSeries } from "./subscription.ts";
test("额度趋势不跨重置周期，不重复统计沿用快照", () => {
  const row = (At, Observed, Used, Reset = 10) => ({
    At,
    Primary: { Observed, Used, Reset, Minutes: 300 },
  });
  const history = [
    row(1, 1, 90, 2),
    row(3, 3, 10),
    row(4, 3, 10),
    row(5, 5, 13),
  ];
  assert.deepEqual(quotaSeries(history, "Primary"), [10, 13]);
  assert.deepEqual(quotaSeries(history, "Secondary"), []);
});
