import test from "node:test";
import assert from "node:assert/strict";
import { rate, change, chooseModels, warnings } from "./health.ts";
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
test("compare equal and unequal traffic samples at the decline thresholds", () => {
  const Current = { Requests: 20, Success: 18, FirstSamples: 20, P95: 1000 };
  const Previous = { Requests: 40, Success: 40, FirstSamples: 20, P95: 500 };
  const check = (overrides) =>
    warnings({ Current: { ...Current, ...overrides }, Previous }, 100);
  assert.equal(check({}).length, 2);
  assert.deepEqual(check({ Requests: 19, FirstSamples: 19 }), []);
  assert.deepEqual(check({ Success: 19, P95: 999 }), []);
  assert.deepEqual(
    warnings(
      {
        Current: { ...Current, Success: 20, P95: 800 },
        Previous: { ...Previous, P95: 400 },
      },
      100,
    ),
    [],
  );
});
test("quality alerts separate versions, tasks and unfinished checks", () => {
  const sample = (At, State) => ({ At, State, Kind: "检索", Version: 1 });
  const Checks = [
    ...Array(5).fill(sample(99, "通过")),
    ...Array(4).fill(sample(100, "通过")),
    sample(100, "未完成"),
    { ...sample(100, "未通过"), Version: 2 },
    { ...sample(100, "未通过"), Kind: "工具" },
  ];
  const report = { Current: {}, Previous: {}, Checks };
  assert.deepEqual(warnings(report, 100), []);
  Checks.push(sample(100, "未通过"));
  assert.deepEqual(warnings(report, 100), ["检索 v1 通过率下降 · 5/5 → 4/5"]);
});
