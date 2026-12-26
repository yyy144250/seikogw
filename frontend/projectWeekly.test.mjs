import test from "node:test";
import assert from "node:assert/strict";
import {
  chartDays,
  weekHeadline,
  weekRange,
  weeklyFact,
} from "./projectWeekly.ts";
const u = (Requests, Known, Input = 0) => ({
  Requests,
  Known,
  Input,
  Output: 0,
});
test("No calls, missing tokens and observed zero stay distinct", () => {
  const Days = [
    { From: 10, Before: u(1, 1), After: u(1, 0) },
    { From: 20, Before: u(0, 0), After: u(2, 1, 120) },
  ];
  assert.deepEqual(chartDays({ Days }, "Token"), {
    days: [
      { From: 10, before: 0, after: null },
      { From: 20, before: null, after: null },
    ],
    peak: 1,
  });
  assert.deepEqual(chartDays({ Days }, "请求"), {
    days: [
      { From: 10, before: 1, after: 1 },
      { From: 20, before: null, after: 2 },
    ],
    peak: 2,
  });
});
test("Weekly headline counts comparable projects only", () => {
  const r = {
    Rows: [
      { Tokens: { Delta: 20 } },
      { Tokens: { Delta: -5 } },
      { Tokens: null },
    ],
    Active: 3,
    Comparable: 2,
  };
  assert.equal(weekHeadline(r), "1 个项目用量增加，1 个项目用量减少");
  assert.match(weekHeadline({ ...r, Comparable: 0 }), /暂无项目/);
  assert.match(weekHeadline({ ...r, Active: 0 }), /本期没有/);
  assert.match(
    weekHeadline({ Rows: [], Unassigned: { After: { Requests: 1 } } }),
    /关联/,
  );
});
test("Last date is inclusive on screen across the year boundary", () => {
  const s = weekRange(+new Date(2025, 11, 29), +new Date(2026, 0, 5));
  assert.match(s, /2025.*12.*29.*2026.*1.*4/);
});
test("Format the magnitude without rounding away numeric evidence", () => {
  assert.equal(
    weeklyFact("216000 Token / 18 次，约 +648000.5 Token。"),
    "216,000 Token / 18 次，约 +648,000.5 Token。",
  );
});
