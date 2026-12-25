import { test } from "node:test";
import assert from "node:assert/strict";
import { environmentExport } from "./environmentExport.ts";

test("exports fixed difference categories and reviewed enums only", () => {
  const secret = "/Users/private/key";
  const rows = [
    "供应商",
    "账号引用",
    "入口模型 / 组",
    "入口档位",
    "入口协议",
    secret,
  ].map((Label) => ({
    Label,
    State: "changed",
    Before: secret,
    After: "high",
    request: secret,
  }));
  rows.push({ Label: "设备", State: secret, After: secret, Before: secret });
  const json = environmentExport(rows, true);
  const text = environmentExport(rows, false);
  for (const s of [json, text]) {
    assert.ok(!s.includes(secret));
    assert.ok(s.includes("high"));
  }
  const report = JSON.parse(json);
  assert.equal(report.version, 1);
  assert.equal(report.checks.length, 5);
  assert.deepEqual(report.checks[0], { field: "供应商", result: "changed" });
  assert.equal(report.checks.at(-1).observed, null);
});
