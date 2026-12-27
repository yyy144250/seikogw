import test from "node:test";
import assert from "node:assert/strict";
import { stopImpact } from "./gatewayStop.ts";

test("use the monitor total, never the truncated call list or historical usage", () => {
  const impact = stopImpact(
    { Usage: { Requests: 1000 } },
    { Total: 135, Calls: [{}] },
  );
  assert.match(impact.requests, /135 个请求/);
  assert.equal(impact.effects.length, 0);
});

test("missing live data differs from an observed idle gateway", () => {
  const state = { Runs: null, Clients: {}, Task: {}, Managed: null };
  for (const missing of [null, {}, { Total: -1 }]) {
    assert.match(stopImpact(state, missing).requests, /无法读取/);
  }
  assert.match(stopImpact(state, { Total: 0 }).requests, /检查时未发现/);
  assert.deepEqual(stopImpact(state, null).effects, []);
});

test("distinguish independent tasks, shared metering, launchers and persistent configurations", () => {
  const state = {
    Runs: [{ Paused: true }, {}],
    Task: { Name: "private-task" },
    Clients: { codex: { Command: "private-command" } },
    Managed: ["workbuddy", "codex-app"],
    LatestProject: { Project: "private-project" },
  };
  const text = stopImpact(state, { Total: 0 }).effects.join("");
  assert.match(text, /结束 2 个独立任务入口/);
  assert.match(text, /共享入口的任务计量/);
  assert.match(text, /移除 1 个终端启动器/);
  assert.match(text, /保留 2 个已登记的客户端配置/);
  assert.match(text, /项目专属终端/);
  assert.doesNotMatch(text, /private|\d+ 个项目|归档成功/);
});

test("a project terminal can outlive the launcher that created it", () => {
  const { effects } = stopImpact({ Clients: {}, LatestProject: {} }, null);
  assert.equal(effects.length, 1);
  assert.match(effects[0], /项目专属终端/);
});
