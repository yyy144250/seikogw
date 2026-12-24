import test from "node:test";
import assert from "node:assert/strict";
import { amount, daysAgo, subtotal } from "./costChange.ts";
test("coverage and small signed amounts", () => {
  assert.equal(
    subtotal({ Requests: 2, Priced: 0, Subscription: 2, Cost: 0 }),
    "无计价",
  );
  assert.equal(subtotal({ Requests: 2, Priced: 1, Cost: 0 }), "$0.00");
  assert.equal(amount(-0.000004, true), "−$0.000004");
  assert.equal(daysAgo(1, Date.parse("2026-01-01T00:01Z")), "2025-12-31");
});
