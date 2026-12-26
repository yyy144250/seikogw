import test from "node:test";
import assert from "node:assert/strict";
import {
  composition,
  recorded,
  coverage,
  jsonSize,
  repeatedSummary,
} from "./contextMetrics.ts";

const shape = {
  Instructions: 100,
  Tools: 200,
  Messages: 300,
  Results: 300,
  Other: 100,
  Total: 1000,
};

test("context sizes use binary units and preserve zero versus unknown", () => {
  assert.equal(jsonSize(0), "0 字节");
  assert.equal(jsonSize(1023), "1023 字节");
  assert.equal(jsonSize(1024), "1 KiB");
  assert.equal(jsonSize(1536), "1.5 KiB");
  assert.equal(jsonSize(1 << 20), "1 MiB");
  assert.equal(jsonSize(5 * 2 ** 30), "5,120 MiB");
  for (const invalid of [undefined, NaN, -1, 3.1])
    assert.equal(jsonSize(invalid), "未知");
});

test("five buckets use the selected shape total and identify ties without sorting", () => {
  const chart = composition(shape);
  assert.equal(chart.total, 1000);
  assert.deepEqual(
    chart.rows.map((r) => r.percent),
    ["10%", "20%", "30%", "30%", "10%"],
  );
  assert.deepEqual(
    chart.leaders.map((r) => r.key),
    ["Messages", "Results"],
  );
  const tiny = composition({
    Instructions: 0,
    Tools: 0,
    Messages: 9999,
    Results: 0,
    Other: 1,
    Total: 10000,
  });
  assert.deepEqual(
    tiny.rows.map((r) => r.percent),
    ["0%", "0%", ">99.9%", "0%", "<0.1%"],
  );
  assert.equal(tiny.leaders[0].key, "Messages");
});

test("missing, empty or inconsistent measurements have no distribution", () => {
  for (const invalid of [
    null,
    undefined,
    {},
    { ...shape, Total: 0 },
    { ...shape, Total: 1001 },
    { ...shape, Other: -1, Total: 899 },
    { ...shape, Tools: NaN },
  ])
    assert.equal(composition(invalid), undefined);
});

test("coverage separates missing, invalid and valid legacy measurements", () => {
  assert.equal(
    coverage({ Requests: 8, Measured: 4, Invalid: 1, Legacy: 2 }),
    "覆盖 4 / 8 次请求 · 缺失 3 次 · 无效 1 次",
  );
  assert.equal(
    coverage({ Requests: 2, Measured: 2, Invalid: 0 }),
    "覆盖 2 / 2 次请求",
  );
});

test("repeated summary uses all results, preserves partial and unknown flags", () => {
  assert.equal(
    repeatedSummary({
      RepeatCount: 7,
      RepeatBytes: 4096,
      Repeated: null,
      Partial: true,
    }),
    "会话内重复携带工具结果 7 次 · 已知 4 KiB（工具记录不全）",
  );
  assert.equal(
    repeatedSummary({ RepeatCount: 2, RepeatBytes: 0, UnknownRepeats: 2 }),
    "会话内重复携带工具结果 2 次 · 体积未知",
  );
  assert.equal(
    repeatedSummary({ RepeatCount: 0, Partial: true }),
    "未观察到重复携带工具结果（工具记录不全）",
  );
});

test("请求明细只展示可识别版本和大小的单次 JSON，累计不套单次上限", () => {
  assert.equal(recorded(shape).total, 1000);
  assert.equal(recorded({ ...shape, Version: 1 }).total, 1000);
  assert.equal(recorded({ ...shape, Version: 2 }), undefined);
  const huge = { ...shape, Messages: 2 ** 21, Total: 2 ** 21 + 700 };
  assert.equal(recorded(huge), undefined);
  assert.equal(composition(huge).total, huge.Total);
  assert.equal(recorded({ ...shape, Other: -1 }), undefined);
});
