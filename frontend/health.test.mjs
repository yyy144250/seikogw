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

import { comparable, outputGap, evidence, trendValue } from "./health.ts";
test("identify changed framing and coverage, without extrapolating from sparse samples", () => {
  const Previous = {
    Requests: 20,
    Success: 20,
    Streams: 20,
    Interrupted: 0,
    Measured: 20,
    CacheSamples: 20,
  };
  const Current = { ...Previous, Interrupted: 1, CacheSamples: 16 };
  const alerts = (overrides) =>
    warnings({ Current: { ...Current, ...overrides }, Previous }, 100);
  assert.equal(alerts({}).length, 2);
  assert.deepEqual(alerts({ Streams: 19, Measured: 19 }), []);
  assert.match(alerts({ Measured: 16 })[1], /计量覆盖/);
  assert.equal(comparable({ ...Current, Legacy: 1 }, Previous), false);
  assert.equal(comparable(Current, Previous), true);
});
test("compare the same model only on sufficient valid outputs", () => {
  const line = (Provider, MeanOutput, OutputSamples = 20, Model = "m") => ({
    Provider,
    Model,
    Current: { OutputSamples, MeanOutput },
  });
  const a = line(2, 512),
    b = line(1, 1024);
  assert.deepEqual(outputGap([a, b]), { low: a, high: b });
  for (const low of [line(2, 512, 19), line(2, 512, 20, "m2"), line(2, 513)]) {
    assert.equal(outputGap([b, low]), undefined);
  }
});
test("charts distinguish gaps from measured zeros and open precise evidence", () => {
  const p = {
    Latest: "r",
    Requests: 2,
    Success: 0,
    FirstSamples: 0,
    P95: 0,
    P95ID: "",
    Streams: 2,
    Interrupted: 1,
    MissingID: "s",
  };
  assert.deepEqual(trendValue(p, "completion"), {
    samples: 2,
    value: 0,
    request: "r",
  });
  assert.deepEqual(trendValue(p, "missing"), {
    samples: 2,
    value: 50,
    request: "s",
  });
  assert.equal(trendValue(p, "latency").value, null);
  assert.deepEqual(
    evidence({ Examples: { p95: "r", output: "r", missing: "s" } }),
    [
      ["s", ["流式缺少结束"]],
      ["r", ["输出最多", "首段 P95 样本"]],
    ],
  );
});
