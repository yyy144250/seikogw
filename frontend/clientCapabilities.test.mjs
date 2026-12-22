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
import { choicesFor } from "./clientCapabilities.ts";
test("hidden and incompatible models stay out of client menus", () => {
  const ms = [
    { ID: "a", Hidden: true, Chat: true },
    { ID: "b", Chat: true, Messages: false },
  ];
  assert.deepEqual(choicesFor(ms, "messages"), []);
  assert.deepEqual(choicesFor(ms, "chat"), ["b"]);
});
