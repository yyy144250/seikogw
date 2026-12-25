import test from "node:test";
import assert from "node:assert/strict";
import { changeHint, leaders } from "./sessionSpend.ts";

test("计量、计价分别选代表，计价为零也保留", () => {
  const sub = { Totals: { Known: 1, Priced: 0, Cost: 100 } };
  const zero = { Totals: { Known: 1, Priced: 1, Cost: 0 } };
  const paid = { Totals: { Known: 1, Priced: 1, Cost: 0.5 } };
  assert.deepEqual(leaders([sub, zero, paid]), { token: sub, cost: paid });
  assert.equal(leaders([zero]).cost, zero);
  assert.equal(leaders([sub]).cost, undefined);
  assert.equal(leaders([]).token, undefined);
});
test("只根据可信结构差异给排查动作", () => {
  assert.match(changeHint("tools", -30, true), /工具定义减少30 B.*无法证明/);
  assert.match(changeHint("results", 20, false), /限定日志/);
  assert.doesNotMatch(changeHint("private", 120, true), /private/);
  assert.doesNotMatch(changeHint("messages", 0, false), /减少/);
});
