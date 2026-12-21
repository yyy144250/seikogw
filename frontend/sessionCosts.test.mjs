import test from "node:test";
import assert from "node:assert/strict";
import { sessionCosts } from "./sessionCosts.ts";
test("按历史价格计算缓存差价，未计价记录仅参与用量", () => {
  const row = {
    Known: true,
    Session: "a",
    Input: 1000000,
    Cached: 900000,
    Priced: true,
    Price: { Input: 2, Cache: 1 },
    Cost: 1.1,
  };
  const s = sessionCosts([
    row,
    { ...row, Price: { Input: 4, Cache: 2 } },
    { ...row, Priced: false, Session: "b", Cached: 0 },
    { ...row, Known: false },
  ]);
  assert.equal(s.comparable, 2);
  assert.equal(s.delta, 2.7);
  assert.deepEqual(
    s.top.map((g) => g.id),
    ["b", "a"],
  );
  assert.equal(s.top[0].priced, 0);
  assert.equal(s.top[1].count, 2);
  assert.equal(sessionCosts([]).comparable, 0);
});
