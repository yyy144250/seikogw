import test from "node:test";
import assert from "node:assert/strict";
import { firstPage, tracePage, successNote } from "./traceReport.ts";

test("前后翻页都固定插入快照和截止时刻，刷新或改筛选后取消固定", () => {
  const q = {
    app: "demo",
    environment: "dev",
    name: "review",
    status: "error",
    days: 7,
    offset: 0,
  };
  const report = { to: 5000, snapshot: 102 };
  const next = tracePage(q, report, 1);
  assert.deepEqual(next, { ...q, ...report, offset: 20 });
  assert.deepEqual(tracePage(next, report, -1), { ...q, ...report });
  assert.deepEqual(firstPage(next), q);
  assert.deepEqual(firstPage({ ...next, days: 1, status: "ok" }), {
    ...q,
    days: 1,
    status: "ok",
  });
});
test("每次成功费用缺失时给出原因，零单价不当成漏计", () => {
  const full = {
    ok: 1,
    runs: 2,
    calls: 3,
    priced: 3,
    costUsd: 0,
    perSuccessUsd: 0,
  };
  assert.match(successNote(full), /总费用/);
  assert.match(successNote({ ...full, ok: 0 }), /没有成功/);
  assert.match(successNote({ ...full, unknown: 1 }), /业务结果/);
  assert.match(successNote({ ...full, dropped: 2 }), /步骤缺失/);
  assert.match(successNote({ ...full, calls: 0, priced: 0 }), /未记录/);
  assert.match(successNote({ ...full, priced: 2 }), /未计价/);
});
