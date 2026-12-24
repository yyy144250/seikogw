import test from "node:test";
import assert from "node:assert/strict";
import { rate, change, chooseModels } from "./health.ts";
test("separate missing observations from zero and compare rates on unequal samples", () => {
  assert.equal(rate(0, 0), "—");
  assert.equal(rate(0, 9), "0.0%");
  assert.equal(
    change({ Success: 2, Requests: 4 }, { Success: 8, Requests: 10 }),
    "-30 个百分点",
  );
  assert.equal(change({ Requests: 0 }, { Requests: 10 }), "无可比数据");
});
test("keep exact model names and all providers, including previous only", () => {
  const line = (Model, Provider, Requests) => ({
    Model,
    Provider,
    Current: { Requests },
  });
  const groups = chooseModels([
    line("a", 1, 0),
    line("a-v2", 2, 1),
    line("a", 2, 3),
  ]);
  assert.deepEqual(
    groups.map(([name, rows]) => [name, rows.length]),
    [
      ["a", 2],
      ["a-v2", 1],
    ],
  );
});
