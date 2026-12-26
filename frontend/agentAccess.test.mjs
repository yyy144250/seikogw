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
