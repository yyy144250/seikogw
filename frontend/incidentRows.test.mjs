import test from "node:test";
import assert from "node:assert/strict";
import { incidentRows } from "./incidentRows.ts";

const row = {
  State: "unknown",
  Count: 1,
  Client: "codex",
  Model: "m",
  Status: 502,
  Kind: "请求失败",
  Outcome: "failure",
  Provider: "-2",
  Project: "p",
  Account: "",
  Reason: "缺少可比证据",
};
test("fold adjacent lookalikes without changing individual samples or order", () => {
  const rows = Array.from({ length: 30 }, (_, i) => ({
    ...row,
    Samples: [String(i)],
  }));
  const folded = incidentRows(rows);
  assert.equal(folded.length, 1);
  assert.deepEqual(folded.flat(), rows);
  assert.deepEqual(incidentRows([]), []);
});
test("folding never crosses a change of visible conditions or a verified group", () => {
  for (const change of [
    { Status: 401 },
    { Similar: true },
    { Title: "收到了网页" },
    { Model: "other" },
    { Client: "cli" },
    { Provider: "1" },
    { Project: "q" },
    { Account: "a" },
    { Kind: "上游异常" },
    { Reason: "另一条原因" },
    { Count: 2 },
    { State: "completed" },
    { State: "failed" },
    { Outcome: "unknown" },
  ]) {
    assert.equal(incidentRows([row, { ...row, ...change }, row]).length, 3);
  }
  for (const change of [
    { Status: undefined },
    { Model: "" },
    { Client: "" },
    { State: "failed" },
  ]) {
    const item = { ...row, ...change };
    assert.equal(incidentRows([item, item]).length, 2);
  }
});
