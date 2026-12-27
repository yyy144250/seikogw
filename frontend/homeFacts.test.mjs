import { test } from "node:test";
import assert from "node:assert/strict";
import { difference, setupHint, issueNote } from "./homeFacts.ts";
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

test("只有 Codex 备份时引导核对接入，重启网关不代表绑定已恢复", () => {
  for (const source of [false, true]) {
    for (const running of [false, true]) {
      const hint = setupHint(source, false, running, true);
      assert.equal(hint.next, "client");
      assert.equal(hint.title, "核对 Codex 接入");
      assert.match(hint.note, /原端口.*恢复接入/);
      assert.match(hint.note, running ? /尚未绑定/ : /已停止/);
      assert.equal(
        setupHint(source, true, running, true).next,
        running ? "wait" : "gateway",
      );
    }
  }
});

test("概览区分失败、未确认和取消，不重复累加限流或截断", () => {
  const base = {
    Requests: 6,
    Completed: 2,
    Canceled: 1,
    FailedCalls: 2,
    Issues: 3,
    Limited: 1,
    Truncated: 1,
  };
  assert.equal(issueNote(base), "2 次失败 · 1 次未确认");
  assert.equal(issueNote({ ...base, Completed: 3 }), "2 次失败");
  assert.equal(
    issueNote({ ...base, Completed: 5, FailedCalls: 0 }),
    "1 次截断",
  );
  assert.equal(issueNote({ ...base, Requests: 0 }), "暂无出口请求");
});
