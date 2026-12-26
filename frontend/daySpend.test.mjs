import test from "node:test";
import assert from "node:assert/strict";
import {
  dailyCandidates,
  dayContext,
  dayGrowth,
  dailyQuery,
  dayShare,
} from "./daySpend.ts";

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

test("日报仅按会话键匹配今日上下文，切换用途或遇到榜外和旧版记录不串行", () => {
  const measured = { Requests: 3, Measured: 2 };
  const d = { Contexts: { one: measured, two: { Measured: 0 } } };
  assert.equal(dayContext(d, true, "two").Measured, 0);
  assert.equal(dayContext(d, true, "one"), measured);
  assert.equal(dayContext(d, false, "one"), undefined);
  for (const key of ["three", "constructor", "__proto__"])
    assert.equal(dayContext(d, true, key), undefined);
  assert.equal(dayContext({}, true, "one"), undefined);
});

test("日报只显示今日会话相邻请求的字节差，跨天时间线另行打开", () => {
  const Growth = {
    Requests: 5,
    Compared: 2,
    Rise: { Index: 2, Delta: 1536, Part: "results", PartDelta: 1800 },
    Fall: { Index: 5, Delta: -736 },
  };
  const d = { Contexts: { s: { Growth } } };
  assert.equal(
    dayGrowth(dayContext(d, true, "s")),
    "今日 2 对相邻请求可比 · 最多增加 1,536 字节 · 最多减少 736 字节",
  );
  assert.equal(dayGrowth(dayContext(d, false, "s")), undefined);
  assert.equal(dayGrowth(dayContext(d, true, "other")), undefined);
  assert.equal(dayGrowth({ Requests: 5 }), undefined);
});

test("今日没有可比相邻请求、可比但持平和只有降幅各自说明", () => {
  const show = (changes) =>
    dayGrowth({ Growth: { Requests: 3, Compared: 0, ...changes } });
  assert.match(show({ Requests: 1 }), /仅 1 次/);
  assert.match(show({}), /没有可比较/);
  assert.match(show({ Compared: 1 }), /入口体积均持平/);
  assert.equal(
    show({ Compared: 1, Fall: { Index: 2, Delta: -32 } }),
    "今日 1 对相邻请求可比 · 最多减少 32 字节",
  );
});

test("日报合并助手和旧版建议，保留 Token 排名、快照内链接和当天的范围", () => {
  const report = {
    Sessions: {
      Tokens: [
        { Kind: "a", PeakID: "one" },
        { Kind: "b", PeakID: "two" },
        { Kind: "c", PeakID: "three" },
        { Kind: "d" },
      ],
    },
    Contexts: {
      a: { Coach: ["carry"] },
      b: { Coach: ["spike"] },
      extra: { Coach: ["other"] },
    },
    Opportunities: [
      { Session: "c", Opportunity: { Kind: "input_growth" } },
      { Session: "b", Opportunity: { Kind: "cache_drop" } },
    ],
  };
  const rows = dailyCandidates(report, (p) => p?.Coach ?? []);
  assert.deepEqual(
    rows.map((r) => [r.Session, r.PeakID, r.tips, r.opportunity?.Kind]),
    [
      ["a", "one", ["carry"], undefined],
      ["b", "two", ["spike"], "cache_drop"],
      ["c", "three", [], "input_growth"],
    ],
  );
  assert.deepEqual(
    dailyCandidates({ ...report, Sessions: { Tokens: null } }, () => []),
    [],
  );
});
