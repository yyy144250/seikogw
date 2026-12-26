import test from "node:test";
import assert from "node:assert/strict";
import { carrySummary } from "./contextMetrics.ts";
import {
  carryLinks,
  gapReason,
  firstSelection,
  checkedPage,
  selectedPair,
} from "./sessionGrowth.ts";

test("choose the greatest confirmed rise, otherwise the last call", () => {
  assert.equal(firstSelection({ Rise: { Index: 25 }, Requests: 41 }), 25);
  assert.equal(firstSelection({ Rise: null, Requests: 41 }), 41);
});
test("only jump within the frozen page and keep the previous page boundary", () => {
  const row = (Index) => ({ ID: String(Index), Index });
  const page = {
    Snapshot: 99,
    Total: 26,
    Start: 25,
    Size: 24,
    Previous: row(24),
    Points: [row(25), row(26)],
  };
  assert.equal(checkedPage(page, 99, 26, 26), page);
  assert.deepEqual(selectedPair(page, 25), {
    previous: row(24),
    point: row(25),
  });
  assert.deepEqual(selectedPair(page, 26), {
    previous: row(25),
    point: row(26),
  });
  for (const change of [
    { Snapshot: 98 },
    { Total: 27 },
    { Previous: null },
    { Previous: row(1) },
    { Points: [row(26), row(25)] },
    { Points: [row(25)] },
  ])
    assert.throws(() => checkedPage({ ...page, ...change }, 99, 26, 25));
  for (const i of [24, 27]) assert.throws(() => checkedPage(page, 99, 26, i));
});

test("distinguish why the adjacent byte comparison is unavailable", () => {
  const reasons = [
    "missing",
    "previous_missing",
    "first",
    "timing",
    "overlap",
    "version",
    "future",
  ].map(gapReason);
  assert.equal(new Set(reasons).size, 7);
  assert.match(reasons[1], /上次缺少/);
  assert.match(reasons[4], /重叠/);
  assert.match(reasons[5], /分类版本/);
  for (const reason of reasons)
    assert.doesNotMatch(reason, /节省|增长了|减少了|0 字节/);
});

test("only link distinct subsequent requests, not each occurrence", () => {
  assert.deepEqual(carryLinks({ NextID: "", LastID: "" }), []);
  assert.deepEqual(carryLinks({ NextID: "b", LastID: "b" }), [
    { id: "b", label: "下次携带" },
  ]);
  assert.deepEqual(
    carryLinks({ NextID: "b", LastID: "c" }).map((link) => link.id),
    ["b", "c"],
  );
});
test("keep unknown tool sizes out of byte totals", () => {
  const first = {
    NewResults: 1,
    ExistingResults: 0,
    Repeats: 3,
    RepeatBytes: 196608,
    UnknownRepeats: 0,
  };
  assert.match(carrySummary(first), /3 次 · 已知 192 KiB/);
  assert.match(
    carrySummary({ ...first, UnknownRepeats: 1 }),
    /另有 1 次大小未知/,
  );
  assert.match(
    carrySummary({ ...first, RepeatBytes: 0, UnknownRepeats: 3 }),
    /体积未知/,
  );
  assert.match(carrySummary({ ...first, Repeats: 0 }), /暂未观察到/);
  assert.match(
    carrySummary({ NewResults: 0, ExistingResults: 2 }),
    /之前出现过/,
  );
});

test("助手指定增长点可不同于最大增长，越界则沿用时间线默认选中项", () => {
  const summary = { Requests: 42, Rise: { Index: 25 } };
  assert.equal(firstSelection(summary, 8), 8);
  for (const bad of [0, 43, 1.5, -1, NaN])
    assert.equal(firstSelection(summary, bad), 25);
});
