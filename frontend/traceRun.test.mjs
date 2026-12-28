import test from "node:test";
import assert from "node:assert/strict";
import { waterfall, modelCost, dollars } from "./traceRun.ts";

test("乱序与并行步骤按父子关系展示，偏移量相对整次运行", () => {
  const spans = [
    { id: "child", parentId: "a", startMs: 40, durationMs: 20 },
    { id: "parallel", startMs: 10, durationMs: 50 },
    { id: "a", startMs: 5, durationMs: 80 },
    { id: "first", parentId: "a", startMs: 15, durationMs: 50 },
    { id: "nested", parentId: "first", startMs: 20, durationMs: 10 },
  ];
  assert.deepEqual(
    waterfall({ spans, durationMs: 100 }).map(
      ({ span, depth, parent, left, width }) => [
        span.id,
        depth,
        parent,
        left,
        width,
      ],
    ),
    [
      ["a", 0, undefined, 5, 80],
      ["first", 1, 1, 15, 50],
      ["nested", 2, 2, 20, 10],
      ["child", 1, 1, 40, 20],
      ["parallel", 0, undefined, 10, 50],
    ],
  );
  assert.equal(spans[0].id, "child");
});

test("瞬时运行不出现 NaN，允许没有步骤", () => {
  const [row] = waterfall({
    durationMs: 0,
    spans: [{ id: "a", startMs: 0, durationMs: 0 }],
  });
  assert.deepEqual([row.left, row.width], [0, 0]);
  assert.deepEqual(waterfall({ durationMs: 0, spans: [] }), []);
});

test("零费用、微额费用与未计价分开；只有服务端可以给出费用", () => {
  assert.equal(dollars(), "—");
  assert.equal(modelCost({ costUsd: 0 }), "$0.00");
  assert.equal(modelCost({ costUsd: 1e-8 }), "<$0.000001");
  assert.equal(modelCost({}), "用量未上报");
  const usage = { input: 10, output: 1 };
  assert.equal(modelCost({ usage }), "未配置单价");
  assert.match(
    modelCost({ usage, price: { input: 2, cached: 1, output: 4 } }),
    /缓存量未知/,
  );
});
