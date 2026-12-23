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
