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
