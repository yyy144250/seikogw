import test from "node:test";
import assert from "node:assert/strict";
import { extensionEntries } from "./extensionEntries.ts";
test("only active contributions target registered pages", () => {
  const calls = [];
  const item = {
    id: "example",
    name: "示例",
    state: "active",
    contributes: {
      pages: [{ id: "view", title: "概览" }],
      commands: [
        { id: "open", title: "查看", page: "view" },
        { id: "bad", page: "unknown" },
      ],
    },
  };
  const entries = extensionEntries(
    [{ ...item, state: "disabled" }, item],
    (...args) => calls.push(args),
  );
  assert.deepEqual(
    entries.map((e) => e.id),
    ["example:page:view", "example:command:open"],
  );
  entries.forEach((e) => e.run());
  assert.deepEqual(calls, [
    ["example", "view"],
    ["example", "view"],
  ]);
});
