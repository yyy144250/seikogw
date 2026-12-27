import test from "node:test";
import assert from "node:assert/strict";
import { exactLookup, focusLabel } from "./usageFilters.ts";
import { period } from "./filters.ts";

test("exact lookup preserves case for IDs and project names, normalizes clients only", () => {
  for (const field of ["ID", "Task", "Project", "Client"]) {
    const result = exactLookup(field, "  Test-ID  ", 10, 20);
    assert.deepEqual(result.query, {
      [field]: field === "Client" ? "test-id" : "Test-ID",
      From: 10,
      Until: 20,
    });
    assert.match(result.title, /精确匹配 · Test-ID$/);
  }
});

test("cross-page search keeps inclusive calendar end and open-ended dates", () => {
  const dates = period(-2, "2026-03-08", "2026-03-08");
  const { query } = exactLookup("Task", "demo", dates.from, dates.until);
  assert.equal(query.From, +new Date(2026, 2, 8));
  assert.equal(query.Until, +new Date(2026, 2, 9));
  assert.deepEqual(exactLookup("ID", "sample", 0, Infinity).query, {
    ID: "sample",
    From: 0,
    Until: 0,
  });
});

test("empty or invalid searches cannot open an unfiltered list", () => {
  assert.equal(exactLookup("ID", "   ", 0, Infinity), undefined);
  assert.equal(exactLookup("Task", "demo", 2, 2), undefined);
  assert.equal(exactLookup("Client", "codex", 10, 9), undefined);
});

test("active dimension labels identify empty groups as well as named ones", () => {
  assert.equal(focusLabel({ field: "Project", key: "" }), "项目 · 未归属");
  assert.equal(focusLabel({ field: "AccountRef", key: "" }), "账号 · 未识别");
  assert.equal(focusLabel({ field: "Session", key: "123" }), "会话 · 123");
  assert.equal(focusLabel({ field: "Client", key: "codex" }), "客户端 · codex");
});
