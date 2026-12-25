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
import { taskReport } from "./sessionCosts.ts";
test("任务报告保留未计价部分并显示缓存差价", () => {
  const a = {
    Task: { Name: "test" },
    Known: true,
    Input: 1000000,
    Cached: 500000,
    Price: { Input: 2, Cache: 1 },
    Cost: 1.5,
    Priced: true,
  };
  const text = taskReport([a, { ...a, Priced: false }]);
  assert.match(text, /已计价 1 次 · 估算 \$1.500000/);
  assert.match(text, /节省 \$0.500000/);
  assert.match(taskReport([{ ...a, Priced: false }]), /估算 未知/);
});
test("cache differences skip invalid and missing counts but preserve explicit zero", () => {
  const row = {
    Provider: 1,
    Model: "m",
    Known: true,
    Priced: true,
    Input: 200,
    Cached: 100,
    Price: { Input: 2, Cache: 1 },
  };
  const r = sessionCosts([
    row,
    { ...row, Provider: 2, Cached: 0, CacheReported: true },
    ...[
      { Cached: 0 },
      { Reasoning: 50, Output: 10 },
      { CacheWrite: 101 },
      { Audit: { Invalid: true } },
      { Audit: { TotalMismatch: true } },
      { SourceKind: "subscription" },
      { RelayOnly: true },
    ].map((x) => ({ ...row, ...x })),
  ]);
  assert.equal(r.comparable, 2);
  assert.equal(r.routes.length, 2);
  assert.equal(r.delta, 0.0001);
  assert.equal(r.routes[1].cached, 0);
});
test("本页会话可定位完整记录，订阅不计入小计", () => {
  const [group] = sessionCosts([
    { ID: "first", Session: "same", Known: true, Input: 50, Cached: 0, Priced: true, Cost: 9, Provider: -2 },
    { ID: "api", Session: "same", Known: true, Input: 10, Cached: 0, Priced: true, Cost: 0.01 },
  ]).top;
  assert.equal(group.request, "first");
  assert.equal(group.count, 2);
  assert.equal(group.priced, 1);
  assert.equal(group.cost, 0.01);
});
