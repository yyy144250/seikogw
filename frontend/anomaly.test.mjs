import test from "node:test";
import assert from "node:assert/strict";
import { findings, auditOutcome } from "./anomaly.ts";
test("a single call can have more than one discrepancy", () => {
  assert.equal(
    findings([
      { Status: 200, Audit: { Invalid: true, Different: true } },
      { Status: 200 },
    ])[0].signals.length,
    2,
  );
});
test("completion labels preserve legacy and limited evidence", () => {
  const row = { Status: 200, Outcome: "success", StreamEnd: "complete" };
  assert.equal(auditOutcome(row), "响应完成");
  assert.equal(
    auditOutcome({ ...row, StreamEnd: "missing", Outcome: "unknown" }),
    "流缺结束",
  );
  assert.equal(auditOutcome({ ...row, StreamEnd: undefined }), "旧版证据");
  assert.equal(auditOutcome({ ...row, Outcome: "canceled" }), "取消");
  assert.equal(
    auditOutcome({ ...row, Outcome: "failure", Generation: "truncated" }),
    "生成受限",
  );
  assert.equal(auditOutcome({ ...row, Outcome: "failure" }), "明确失败");
});
import { auditSignals } from "./anomaly.ts";
test("raw evidence precedes normalization and missing evidence stays readable", () => {
  assert.deepEqual(
    auditSignals({
      Invalid: true,
      TotalMismatch: true,
      Detail: { Field: "cached_tokens", Value: 6, Limit: 5 },
      Total: { Value: 9, Limit: 7 },
    }),
    ["cached_tokens 上报 6，上限 5", "总 Token 上报 9，输入输出合计 7"],
  );
  assert.equal(auditSignals({ Invalid: true }).length, 1);
});

test("200 missing terminal evidence cannot seed the density baseline", () => {
  const rows = Array.from({ length: 9 }, (_, At) => ({
    At,
    Status: 200,
    StreamEnd: At === 0 ? "missing" : "complete",
    Outcome: At === 0 ? "unknown" : "success",
    Known: true,
    Audit: { Reported: true },
    Input: At === 8 ? 3000 : 1200,
    Adapted: { Total: 5000 },
  }));
  assert.equal(findings(rows).length, 0);
});

test("failed response keeps metering contradictions", () => {
  const row = { Status: 401, Outcome: "failure", Audit: { Invalid: true } };
  assert.equal(findings([row]).length, 1);
});

test("density verdict for a request stays visible without its reference page", () => {
  const row = {
    ID: "target",
    Status: 200,
    Outcome: "success",
    StreamEnd: "complete",
    Audit: {},
  };
  const density = { target: { Samples: 8, Ratio: 2.5 } };
  assert.equal(findings([row], density).length, 1);
});
