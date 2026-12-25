import test from "node:test";
import assert from "node:assert/strict";
import { dailyQuery, dayShare } from "./daySpend.ts";

test("日报明细沿用概览的水位、当地日界和截至毫秒", () => {
  const d = { Snapshot: 50, Day: 100, AsOf: 450 };
  for (const filter of [
    { Session: "s" },
    { Purpose: "title" },
    { ID: "peak" },
    { Outcome: "failure" },
  ]) {
    assert.deepEqual(dailyQuery(d, filter), {
      ...filter,
      Snapshot: 50,
      From: 100,
      Until: 451,
      Outlet: true,
    });
  }
});
test("日报份额分母含未归属，不重复加入缓存，不给未知计价算占比", () => {
  const all = { Input: 900, Output: 100, Cached: 800, Cost: 5 };
  const g = {
    Known: 1,
    Input: 300,
    Output: 100,
    Cached: 100,
    Priced: 0,
    Cost: 0,
  };
  assert.equal(dayShare(g, all, false), "40.0%");
  assert.equal(dayShare(g, all, true), "");
  assert.equal(dayShare({ ...g, Priced: 1 }, all, true), "0.0%");
  assert.equal(dayShare({ ...g, Priced: 1 }, { ...all, Cost: 0 }, true), "");
});
