import { test } from "node:test";
import assert from "node:assert/strict";
import { difference, setupHint } from "./homeFacts.ts";
test("distinguish actual zero from unreported usage and partial pricing", () => {
  const a = {
    Requests: 2,
    Issues: 0,
    Known: 2,
    Priced: 2,
    Cost: 0,
    Input: 0,
    Output: 0,
  };
  const b = { ...a, Issues: 1, Cost: 1, Input: 4, Output: 1 };
  assert.equal(difference(a, b, "Cost", String), "较昨日同期 −1");
  assert.equal(difference(a, b, "Tokens", String), "较昨日同期 −5");
  assert.equal(difference(a, b, "Issues", String), "较昨日同期 −1");
  assert.equal(difference(a, b, "Requests", String), "与昨日同期持平");
  assert.match(difference({ ...a, Priced: 1 }, b, "Cost", String), /计价不全/);
  assert.match(difference(a, { ...b, Known: 0 }, "Tokens", String), /计量不全/);
  assert.match(difference(a, { Requests: 0 }, "Requests", String), /无请求/);
});

test("native Codex can be configured before adding a separate provider", () => {
  assert.match(setupHint(false, false).note, /Codex/);
  assert.equal(setupHint(false, true).title, "等待首次调用");
  assert.equal(setupHint(true, true).title, "等待首次调用");
  assert.equal(setupHint(true, false).title, "接入开发工具");
});

test("接入配置、网关进程和首次调用分别判断", () => {
  for (const source of [true, false]) {
    assert.equal(setupHint(source, false, false).next, "client");
    assert.equal(setupHint(source, true, false).next, "gateway");
    assert.equal(setupHint(source, true, true).next, "wait");
    assert.doesNotMatch(setupHint(source, true, true).note, /已生效/);
  }
});
