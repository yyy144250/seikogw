import test from "node:test";
import assert from "node:assert/strict";
import { firstSelection, checkedPage, selectedPair } from "./sessionGrowth.ts";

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
