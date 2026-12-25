import { test } from "node:test";
import assert from "node:assert/strict";
import { issue, recentIssues } from "./activityIssues.ts";
const call = (status, at) => ({
  At: at,
  DurationMS: 5,
  Client: "codex",
  LauncherRevision: "v1",
  ExpectedModel: "m",
  StreamEnd: "none",
  Provider: 1,
  AccountRef: "a",
  Model: "m",
  Upstream: "model",
  Path: "responses",
  Protocol: "responses",
  StreamRequested: false,
  Attempts: 1,
  Status: status,
  Wire: { Inbound: "high", Attempts: [{ Effort: "high", Status: status }] },
});
test("recover only from newer, matching complete evidence", () => {
  const r = call(401, 10),
    ok = call(200, 30);
  const [group] = recentIssues([r, ok, call(401, 1)]);
  assert.equal(group.success, ok);
  assert.equal(group.count, 2);
  for (const diff of [
    { At: 12 },
    { LauncherRevision: "v2" },
    { LauncherRevision: undefined },
    { OriginDevice: "peer" },
    { Client: "other" },
    { AccountRef: "b" },
    { Task: { ID: "t" } },
    { Wire: undefined },
    { Wire: { ...ok.Wire, Truncated: true } },
    { StreamRequested: undefined },
    { StreamRequested: true },
    { Model: "other" },
    { Failure: "stream" },
  ]) {
    assert.ok(!recentIssues([r, { ...ok, ...diff }])[0].success);
  }
  assert.ok(!recentIssues([r, ok, call(401, 50)])[0].success);
  assert.ok(!recentIssues([r])[0].success);
});
test("local limits, fallback, incomplete stream and uncertain effort", () => {
  const ok = call(200, 30);
  assert.equal(issue(call(429, 10)).target, "accounts");
  assert.equal(
    issue({ ...call(429, 10), Task: { ID: "t" }, Attempts: 0 }).target,
    "tasks",
  );
  assert.equal(issue({ ...ok, Failure: "事件流中断" }).target, "health");
  assert.equal(
    issue({
      ...ok,
      Attempts: 2,
      Wire: {
        Inbound: "high",
        Attempts: [
          { Status: 405, Effort: "high" },
          { Status: 200, Effort: "high", Fallback: true },
        ],
      },
    }),
    undefined,
  );
  for (const effort of ["unknown", "other", "high"])
    assert.equal(
      issue({
        ...ok,
        Wire: { Inbound: "high", Attempts: [{ Effort: effort }] },
      }),
      undefined,
    );
  assert.equal(
    issue({ ...ok, Wire: { Inbound: "high", Attempts: [{ Effort: "unset" }] } })
      .target,
    "routes",
  );
  assert.equal(issue({ ...ok, Audit: { Invalid: true } }).target, "usage");
  assert.equal(issue({ ...ok, Audit: { Different: true } }).target, "models");
});

test("truncation and refusal have distinct next steps even with HTTP 200", () => {
  const r = { ...call(200, 30), Outcome: "failure", Generation: "truncated" };
  assert.match(issue(r).title, /截断/);
  assert.match(issue({ ...r, Generation: "refused" }).title, /拒绝/);
  assert.equal(
    recentIssues([call(401, 10), r]).find((x) => x.row.Status === 401).success,
    undefined,
  );
});

import { diagnosticSummary } from "./activityIssues.ts";
test("diagnostic cards separate confirmed symptoms from explanations", () => {
  const ok = { ...call(200, 2), Outcome: "success" };
  assert.equal(diagnosticSummary(ok).title, "本次响应已完成");
  for (const code of [401, 429]) {
    const denied = diagnosticSummary({ ...call(code, 3), Outcome: "failure" });
    assert.match(denied.title, new RegExp(String(code)));
    assert.equal(denied.strength, "直接记录");
  }
  const missing = diagnosticSummary({
    ...ok,
    Outcome: "unknown",
    StreamEnd: "missing",
  });
  assert.equal(missing.strength, "证据有限");
  assert.match(missing.title, /缺少结束/);
  assert.equal(
    diagnosticSummary({ ...ok, StreamEnd: undefined }).strength,
    "证据不足",
  );
  assert.equal(
    diagnosticSummary({ ...ok, Audit: { Different: true } }).strength,
    "证据有限",
  );
  assert.equal(
    diagnosticSummary({ ...ok, Outcome: "failure", Generation: "failed" })
      .title,
    "上游报告生成失败",
  );
  assert.equal(
    diagnosticSummary({ ...ok, OmittedTools: 1 }).title,
    "适配时省略了工具",
  );
  assert.equal(
    diagnosticSummary({ ...ok, Outcome: "canceled", StreamEnd: "canceled" })
      .title,
    "请求中断",
  );
  for (const Status of [405, 501]) {
    const fallback = {
      ...ok,
      Attempts: 2,
      Wire: {
        Inbound: "high",
        Attempts: [
          { Status, Effort: "high" },
          { Status: 200, Effort: "high", Fallback: true },
        ],
      },
    };
    assert.equal(diagnosticSummary(fallback).title, "协议回退后已完成");
    assert.doesNotMatch(
      diagnosticSummary({
        ...fallback,
        Wire: { ...fallback.Wire, Truncated: true },
      }).title,
      /回退/,
    );
  }
});

test("本机诊断区分网关 502 和上游返回网页，取消优先", () => {
  const e = {
    ...call(502, 10),
    Outcome: "failure",
    Problem: {
      Stage: "读取回复",
      Title: "收到了网页",
      Hint: "检查代理",
      Code: "html",
      UpstreamStatus: 200,
    },
  };
  e.Wire.Attempts[0].Status = 200;
  assert.deepEqual(diagnosticSummary(e), {
    title: "收到了网页",
    hint: "检查代理",
    strength: "读取回复",
    target: "health",
  });
  assert.equal(issue({ ...e, Outcome: "canceled" }).title, "请求中断");
});
