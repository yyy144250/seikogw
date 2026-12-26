import test from "node:test";
import assert from "node:assert/strict";
import { growthPlot, indexTicks, moveColumn, parts } from "./growthPlot.ts";

const Shape = {
  Instructions: 128,
  Tools: 256,
  Messages: 512,
  Results: 128,
  Other: 0,
  Total: 1024,
};
const points = [
  { Index: 25, ID: "a", At: 10, Shape, Input: null },
  { Index: 26, ID: "b", At: 10, Shape: null, Input: 0 },
  { Index: 27, ID: "c", At: 20, Input: 200000 },
  { Index: 28, ID: "d", At: 30, Shape: { ...Shape, Other: 1024, Total: 2048 } },
];

test("入口保留五项、全局序号和缺口，柱高按字节数等比显示", () => {
  const { columns, ticks, unit } = growthPlot(points, "json");
  assert.deepEqual(
    parts.map((k) => Shape[k]),
    [128, 256, 512, 128, 0],
  );
  assert.deepEqual(
    columns.map((c) => c.point.Index),
    [25, 26, 27, 28],
  );
  assert.deepEqual(
    columns.map((c) => c.height),
    [50, null, null, 100],
  );
  assert.equal(columns[0].label, "1,024 字节");
  assert.equal(unit, "KiB");
  assert.equal(ticks.at(-1), "2");
});

test("Token 独立缩放，缺测不当作零，零不当作缺测", () => {
  const { columns, unit } = growthPlot(points, "input");
  assert.equal(unit, "Token");
  assert.deepEqual(
    columns.map((c) => c.height),
    [null, 0, 100, null],
  );
  assert.deepEqual(
    columns.map((c) => c.label),
    ["未上报", "0 Token", "200,000 Token", "未上报"],
  );
  assert.deepEqual(growthPlot(points.slice(0, 2), "input").ticks, ["0", "1"]);
  assert.equal(
    growthPlot(points.slice(1, 3), "json").columns.every(
      (c) => c.value === null,
    ),
    true,
  );
});

test("单位切换和量级悬殊的请求均不拉伸、不截顶", () => {
  for (const [size, expected] of [
    [1023, "字节"],
    [1024, "KiB"],
    [1048575, "KiB"],
    [1048576, "MiB"],
    [2097152, "MiB"],
  ]) {
    const { columns, unit } = growthPlot(
      [2, size].map((Total) => ({ Shape: { Total } })),
      "json",
    );
    const [small, large] = columns.map((c) => c.height);
    assert.equal(unit, expected);
    assert.ok(small > 0 && large <= 100);
    assert.ok(Math.abs(large / small - size / 2) < 1e-8);
  }
});

test("单次、两次及窄窗口满页都保留首尾标签，中间按可用宽度取样", () => {
  assert.deepEqual(indexTicks(1, 240, 1), [0]);
  assert.deepEqual(indexTicks(2, 240, 1), [0, 1]);
  const narrow = indexTicks(24, 248, 4);
  assert.equal(narrow[0], 0);
  assert.equal(narrow.at(-1), 23);
  assert.ok(narrow.length > 2 && narrow.length < 24);
  assert.ok(
    narrow.slice(1).every((v, i) => ((v - narrow[i]) * 248) / 24 >= 42),
  );
  assert.equal(indexTicks(24, 740, 2).length, 24);
});

test("键盘按页内位置移动，缺测仍可选，首尾不越界", () => {
  assert.equal(moveColumn("ArrowLeft", 2, 4), 1);
  assert.equal(moveColumn("ArrowRight", 0, 4), 1);
  assert.equal(moveColumn("ArrowLeft", 0, 4), 0);
  assert.equal(moveColumn("ArrowRight", 3, 4), 3);
  assert.equal(moveColumn("Home", 2, 4), 0);
  assert.equal(moveColumn("End", 1, 4), 3);
  assert.equal(moveColumn("End", 0, 1), 0);
  assert.equal(moveColumn("Tab", 1, 4), undefined);
});
