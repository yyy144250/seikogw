import { test } from "node:test";
import assert from "node:assert/strict";
import { budgetStatus } from "./runBudget.ts";
test("Extending a cap does not unblock other limits", () => {
  const t = { Limit: 20, Used: 20, USD: 1, Spent: 0, Uncertain: false };
  assert.equal(budgetStatus(t, false).ready, false);
  t.Limit += 5;
  assert.equal(budgetStatus(t, false).ready, true);
  assert.equal(budgetStatus(t, true).ready, false);
  assert.equal(budgetStatus({ ...t, Spent: 1 }, false).ready, false);
  assert.equal(budgetStatus({ ...t, Uncertain: true }, false).ready, false);
});

import { processStatus } from "./runBudget.ts";
test("process reports do not infer approval from a blocked gateway", () => {
  const empty = { Running: 0, Approval: 0, Exited: 0, Failed: 0, Unknown: 0 };
  assert.equal(processStatus(empty), "尚未启动");
  assert.equal(
    processStatus({ ...empty, Running: 1, Unknown: 1, Approval: 2 }),
    "运行中 1 · 等待审批 2 · 状态未知 1",
  );
});

import { callResult } from "./runBudget.ts";
test("last call and success rate are distinct from local request limits", () => {
  assert.equal(callResult({ Calls: 0 }), null);
  const r = callResult({
    Calls: 3,
    Successes: 2,
    LastStatus: 502,
    LastMS: 1280,
    Requests: 4,
  });
  assert.equal(r.success, false);
  assert.equal(r.rate, "66.7%");
  assert.equal(r.elapsed, "1.28 秒");
  assert.equal(
    callResult({ Calls: 1, Successes: 1, LastStatus: 200, LastMS: 0.5 })
      .elapsed,
    "<1 毫秒",
  );
});

import { taskNotice } from "./runBudget.ts";
test("explicit approvals take precedence over quota notices", () => {
  const r = { Process: { Approval: 1 }, Task: { Used: 2, Limit: 2 } };
  assert.match(taskNotice(r), /审批/);
  r.Process.Approval = 0;
  assert.equal(taskNotice(r), "次数已用完");
  r.Task.Limit = 7;
  assert.equal(taskNotice(r), "");
});

test("warn near entry limits with no invented budget", () => {
  const r = { Process: {}, Task: { Used: 8, Limit: 10 } };
  assert.equal(taskNotice(r), "剩余 2 次请求");
  r.Task = { Used: 8, Limit: 0, Spent: 4, USD: 5 };
  assert.match(taskNotice(r), /80%/);
  r.Task.USD = 0;
  assert.equal(taskNotice(r), "");
});
