import test from "node:test";
import assert from "node:assert/strict";
import { extensionEntries } from "./extensionEntries.ts";
import { commands, findCommands } from "./navigation.ts";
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

test("同名内置和本地插件各自授权，页面与命令按来源打开", () => {
  const local = {
    id: "example.usage-insights",
    name: "用量洞察",
    state: "active",
    contributes: {
      pages: [{ id: "overview", title: "用量洞察" }],
      commands: [{ id: "open", title: "打开用量洞察", page: "overview" }],
    },
  };
  const builtin = { ...local, id: "seikogw.usage-insights", builtin: true };
  const calls = [];
  const entries = extensionEntries([local, builtin], (...args) =>
    calls.push(args),
  );
  const all = commands(() => {}, { extensions: entries });
  assert.deepEqual(
    entries
      .filter((entry) => entry.kind === "page")
      .map((entry) => entry.title),
    ["用量洞察（本地）", "用量洞察"],
  );
  for (const [source, id] of [
    ["内置", builtin.id],
    ["本地", local.id],
  ]) {
    const matches = findCommands(all, source + " 用量洞察", []);
    assert.equal(matches.length, 2);
    for (const entry of matches) {
      entry.run();
      assert.deepEqual(calls.pop(), [id, "overview"]);
    }
  }
  const remaining = extensionEntries(
    [local, { ...builtin, state: "disabled" }],
    () => {},
  );
  assert.deepEqual(
    remaining.map((x) => x.id),
    [
      "example.usage-insights:page:overview",
      "example.usage-insights:command:open",
    ],
  );
});
