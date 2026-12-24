import test from "node:test";
import assert from "node:assert/strict";
import { findings } from "./anomaly.ts";
test("only compare earlier matching samples with sufficient volume", () => {
  const history = Array.from({ length: 8 }, (_, At) => ({
    At,
    Status: 200,
    Audit: { Reported: true },
    Provider: 1,
    Known: true,
    Input: 1200,
    Adapted: { Total: 5000 },
  }));
  const r = { ...history[0], At: 9, Input: 3000 };
  assert.equal(findings([r, ...history]).length, 1);
  for (const patch of [
    { Provider: 2 },
    { AccountRef: "other" },
    { At: 7 },
    { Input: 1234 },
    { Adapted: { Total: 6400 } },
    { Adapted: { Total: 5000, Tools: 2 } },
    { Failure: "bad" },
  ])
    assert.equal(findings([...history, { ...r, ...patch }]).length, 0);
  assert.equal(
    findings([
      { ...r, Audit: { Invalid: true, Different: true } },
      { ...r, Audit: undefined },
    ])[0].signals.length,
    2,
  );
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
