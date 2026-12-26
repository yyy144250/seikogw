import test from "node:test";
import assert from "node:assert/strict";
import {
  projectTitle,
  leadingChange,
  displayRows,
  comparison,
  healthQuery,
} from "./projectHealth.ts";
const sample = (n, id = "abc") => ({
  Key: id,
  Label: "demo / " + id,
  Before: { Requests: 1 },
  After: { Requests: 1, Known: 1, Input: n, Output: 20, FailedCalls: 0 },
  Tokens: { Delta: n - 50 },
});
test("Only complete periods compete for growth", () => {
  const rising = sample(100),
    falling = sample(20, "def"),
    unknown = { ...sample(400, "ghi"), Tokens: null };
  assert.equal(leadingChange({ Rows: [unknown] }).covered, 0);
  assert.equal(leadingChange({ Rows: [falling, unknown] }).row, undefined);
  assert.deepEqual(leadingChange({ Rows: [rising, falling, unknown] }), {
    title: "demo 增长最多",
    covered: 2,
    row: rising,
  });
  assert.equal(projectTitle(rising), "demo");
  assert.equal(comparison(unknown), "计量不全");
  assert.equal(comparison(sample(50)), "0");
  assert.equal(
    comparison({ ...rising, Before: { Requests: 0 } }),
    "上期无记录",
  );
  assert.equal(
    comparison({ ...falling, After: { Requests: 0 } }),
    "本期无记录",
  );
});
test("Search and sorting preserve identity and the original leader", () => {
  const rows = [sample(100), sample(0, "def"), sample(200, "ghi")];
  rows[1].After.FailedCalls = 1;
  assert.equal(displayRows(rows, " DEf ", "变化")[0].Key, "def");
  assert.equal(displayRows(rows, "demo", "用量")[0].Key, "ghi");
  assert.equal(displayRows(rows, "", "失败")[0].Key, "def");
  assert.equal(rows[0].Key, "abc");
});
test("Activity reads one side and doesn't mix projects", () => {
  const report = { Period: { Previous: 5, From: 10, Until: 15 }, Snapshot: 23 };
  assert.deepEqual(healthQuery(report, "-"), {
    Outlet: true,
    Snapshot: 23,
    Unassigned: true,
    From: 10,
    Until: 15,
  });
  assert.deepEqual(healthQuery(report, "abc", "before"), {
    Outlet: true,
    Snapshot: 23,
    ProjectID: "abc",
    From: 5,
    Until: 10,
  });
});
