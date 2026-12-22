import test from "node:test";
import assert from "node:assert/strict";
import { summarize } from "./usageStats.ts";
const row = {
  At: 1700000000000,
  Provider: 1,
  Model: "alias",
  Upstream: "hy4",
  Known: true,
  Input: 100,
  Output: 30,
  Cached: 90,
  Reasoning: 20,
  Priced: true,
  Cost: 0.5,
};
test("按供应商区分同名模型，缓存和推理不重复相加", () => {
  const s = summarize([
    row,
    { ...row, Provider: 2, Priced: false },
    { ...row, Known: false, Priced: false },
  ]);
  assert.equal(s.models.length, 2);
  assert.equal(s.input + s.output, 260);
  assert.equal(s.cache, 180);
  assert.equal(s.reason, 40);
  assert.equal(s.cost, 0.5);
  assert.equal(s.known, 2);
  assert.equal(s.series.length, 1);
  assert.equal(s.series[0][1].count, 2);
});
test("趋势只保留最近 24 个有用量的日期，汇总保留全部", () => {
  const s = summarize(
    Array.from({ length: 30 }, (_, i) => ({
      ...row,
      At: row.At - i * 86400000,
    })),
  );
  assert.equal(s.hourly, false);
  assert.equal(s.series.length, 24);
  assert.equal(s.input, 3000);
  assert.deepEqual(summarize([]).series, []);
});
import { accountUsage } from "./usageStats.ts";
test("只统计同一来源和账号，旧记录不推断归属", () => {
  const a = {
    ...row,
    SourceKind: "subscription",
    AccountRef: "a",
    Status: 200,
  };
  assert.match(
    accountUsage(
      [row, a, { ...a, SourceKind: "api" }, { ...a, AccountRef: "b" }],
      "subscription",
      "a",
    ),
    /1 条 · 0 次失败 · 130/,
  );
});
import { performanceSummary } from "./usageStats.ts";
test("耗时排除失败请求和缺失首段，重试只计算额外尝试", () => {
  const r = performanceSummary([
    { Status: 200, Attempts: 2, FirstMS: 0, DurationMS: 700 },
    { Status: 200, Attempts: 1, FirstMS: 30, DurationMS: 900 },
    { Status: 503, Attempts: 0, DurationMS: 5000 },
  ]);
  assert.deepEqual(
    [r.success, r.first, r.p95, r.retries, r.failures],
    [2, 30, 900, 1, [[503, 1]]],
  );
  assert.equal(performanceSummary([]).p95, undefined);
});
import { highlights } from "./usageStats.ts";
test("概览定位原请求，排除未知价格与用量", () => {
  assert.deepEqual(
    highlights([
      { ...row, ID: "ok" },
      {
        ...row,
        ID: "error",
        Input: 999,
        Cost: 9,
        Known: false,
        Priced: false,
        Status: 502,
      },
    ]).map((v) => v.id),
    ["ok", "ok", "error"],
  );
});
