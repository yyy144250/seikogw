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

import { connection, questions } from "./agentAccess.ts";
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
