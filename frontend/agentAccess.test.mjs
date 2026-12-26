import test from "node:test";
import assert from "node:assert/strict";
import { configText } from "./agentAccess.ts";

test("copy only the selected client configuration, independent of permission", () => {
  const access = {
    Enabled: false,
    Amounts: false,
    Codex: "toml",
    Claude: "json",
  };
  assert.equal(configText(access, "Codex"), "toml");
  assert.equal(
    configText({ ...access, Enabled: true, Amounts: true }, "Claude Code"),
    "json",
  );
});

import { connection, connectionHint, questions } from "./agentAccess.ts";
test("distinguish current connections from calls during this grant", () => {
  const empty = { Enabled: true, Clients: 0, Calls: 0, LastCall: 0 };
  assert.match(connection(empty), /当前无连接.*尚未收到/);
  assert.match(connection({ ...empty, Clients: 1 }), /1 个本机连接.*尚未收到/);
  assert.match(
    connection({ ...empty, Calls: 2, LastCall: 123 }),
    /当前无连接.*已收到 2 次调用/,
  );
  assert.equal(connection({ ...empty, Enabled: false }), "");
  assert.ok(questions.every((q) => q.includes("SeikoGW")));
});

test("a completed connection does not imply a broken path", () => {
  const idle = { Enabled: true, Clients: 0, Calls: 1 };
  assert.match(connectionHint(idle), /已结束/);
  assert.doesNotMatch(connectionHint(idle), /路径/);
  assert.match(connectionHint({ ...idle, Calls: 0 }), /路径/);
  assert.equal(connectionHint({ ...idle, Clients: 1 }), "");
});

test("上下文提问区分当日与完整会话并要求说明覆盖率", () => {
  const q = questions.find((text) => text.includes("today_context"));
  assert.match(q, /today_sessions.*同一连接.*session_review.*session_context/);
  assert.match(q, /覆盖.*不能直接换算/);
});

test("增长提问只根据脱敏汇总描述相邻变化", () => {
  const q = questions.find((text) => text.includes("adjacent_json_changes"));
  assert.match(q, /多少对相邻请求.*缺少记录或并列.*别猜测具体请求/);
});

test("助手提问主动区分增长趋势、重复携带和执行，并保留只读边界", () => {
  const q = questions.find((text) => text.includes("advice"));
  assert.match(q, /today_sessions.*同一连接.*session_review/);
  assert.match(q, /当天和整段会话.*证据不足.*重复携带不等于重复执行.*复查指标.*不要修改设置/);
});
