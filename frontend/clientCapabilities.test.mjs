import test from "node:test";
import assert from "node:assert/strict";
import { available } from "./clientCapabilities.ts";
test("new tools are matched by protocol independently of brand", () => {
  const a = { ID: "another", Name: "Other", Protocol: "responses" };
  const b = { ...a, ID: "other", Protocol: "chat" };
  assert.deepEqual(available([a, b], ["responses"]), [a]);
  assert.deepEqual(available([a, b], []), []);
  assert.deepEqual(available([a, b], ["chat", "responses"]), [a, b]);
});
