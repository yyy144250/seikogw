// Run only against the isolated collector started by scripts/trace-agent.sh.
import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { existsSync, readFileSync } from "node:fs";

const { SEIKO_TRACE_DB: db, SEIKO_TRACE_TOKEN: token, SEIKO_TRACE_ENDPOINT: endpoint } = process.env;
assert.match(endpoint, /^http:\/\/127\.0\.0\.1:\d+$/);
assert.ok(token && db);

function checkPrivacy(data) {
  for (const marker of [token, "dummy-local-review-key", "private-demo-", "Review revision",
    "return total", "REQUEST_CHANGES", "call_4"]) {
    assert.ok(!data.includes(marker), "Unexpected credential or message content in telemetry");
  }
}

function query(command, ...args) {
  const output = execFileSync(process.argv[2],
    [command, "-app", "review-agent", "-env", "demo", "-json", ...args], { encoding: "utf8" });
  checkPrivacy(output);
  return JSON.parse(output);
}

function expectFields(actual, expected) {
  for (const [key, value] of Object.entries(expected)) assert.equal(actual[key], value, key);
}

function expectUsd(actual, expected) {
  assert.ok(Math.abs(actual - expected) < 1e-12, `Expected $${expected}, got $${actual}`);
}

const { stats, models, stages, steps, rows } = query("report");
expectFields(stats, {
  runs: 4, ok: 3, error: 1, canceled: 0, unknown: 0, dropped: 0,
  calls: 8, modelErrors: 1, metered: 6, priced: 6, input: 800, output: 160,
  cached: 240, cacheReports: 6, reasoning: 40, reasoningReports: 6, perSuccessUsd: undefined
});
expectUsd(stats.costUsd, 0.002);
assert.equal(models.length, 1);
assert.equal(stages.length, 2);
for (const [name,calls,cost] of [["plan",5,0.00108],["summarize",3,0.00092]]) {
  const stage = stages.find(row => row.name === name);
  assert.equal(stage.calls, calls);
  expectUsd(stage.costUsd, cost);
}
expectFields(models[0], {
  name: "demo-mini", provider: "openai", calls: 8, errors: 1, metered: 6, priced: 6,
  input: 800, output: 160
});
expectUsd(models[0].costUsd, stats.costUsd);
for (const [name, kind, calls, errors] of [
  ["plan", "step", 4, 0], ["read_diff", "tool", 4, 1],
  ["summarize", "step", 3, 0], ["decide", "step", 3, 0]
]) {
  expectFields(steps.find(step => step.name === name), { kind, calls, errors });
}

// Four plans at $0.00027 and two metered summaries at $0.00046.
// The fully priced group includes the plan of the failed review.
const complete = query("report", "-name", "review").stats;
expectFields(complete, { runs: 2, ok: 1, error: 1, calls: 3, priced: 3 });
expectUsd(complete.costUsd, 0.001);
expectUsd(complete.perSuccessUsd, 0.001);
const failed = query("report", "-status", "error").stats;
expectFields(failed, { runs: 1, calls: 1, priced: 1, perSuccessUsd: undefined });
expectUsd(failed.costUsd, 0.00027);

assert.equal(new Set(rows.map(row => row.traceId)).size, 4);
const details = rows.map(row => query("show", "-trace", row.traceId));
for (const { spans, status } of details) {
  const tool = spans.find(span => span.kind === "tool");
  expectFields(tool, { name: "read_diff", status });
  for (const span of spans.filter(s => s.kind === "model")) {
    const parent = spans.find(s => s.id === span.parentId);
    assert.ok(parent?.name === "plan" || parent?.name === "summarize");
    if (span.usage) {
      assert.deepEqual(span.price, { input: 2, cached: 1, output: 4 });
      expectUsd(span.costUsd, parent.name === "plan" ? 0.00027 : 0.00046);
    } else {
      assert.equal(span.costUsd, undefined);
    }
  }
}
const retry = details.find(run => run.spans.some(s => s.kind === "model" && s.status === "error"));
expectFields(retry, { status: "ok", name: "review-incomplete" });
const plan = retry.spans.find(s => s.name === "plan");
assert.deepEqual(retry.spans.filter(s => s.parentId === plan.id).map(s => s.status), ["error", "ok"]);
assert.equal(details.flatMap(run => run.spans)
  .filter(s => s.kind === "model" && s.status === "ok" && !s.usage).length, 1);

// Re-send the wire payload, without collector-owned price fields.
async function replay(run) {
  const response = await fetch(endpoint + "/v1/runs", {
    method: "POST", redirect: "error", signal: AbortSignal.timeout(3000),
    headers: { Authorization: "Bearer " + token, "Content-Type": "application/json" },
    body: JSON.stringify(run)
  });
  await response.body?.cancel();
  return response.status;
}
const wire = { ...retry, spans: retry.spans.map(({ price, costUsd, ...span }) => span) };
assert.equal(await replay(wire), 200);
assert.equal(await replay({ ...wire, status: "error" }), 409);
assert.deepEqual(query("report").stats, stats);
for (const path of [db, db + "-wal", db + "-journal"]) {
  if (existsSync(path)) checkPrivacy(readFileSync(path));
}
console.log("已核对明细、重试、缺失用量、失败成本、重复上报和隐私字段。");
