import test from "node:test";
import assert from "node:assert/strict";
import { setImmediate } from "node:timers/promises";
import {
  groupModels,
  modelSources,
  syncQueue,
  syncFailure,
  sourceKey,
  toggleClosed,
} from "./modelSources.ts";

const provider = {
  ID: 2,
  Name: "TokenLink",
  Enabled: true,
  URL: "https://example.org",
  Keys: [
    { ID: 1, Name: "one", Enabled: true, Source: "local" },
    { ID: 2, Name: "two", Enabled: true, Source: "env" },
    { ID: 3, Enabled: true, Source: "pending" },
    { ID: 4, Enabled: false, Source: "local" },
  ],
};
const sources = modelSources(
  [provider, { ...provider, Enabled: false }],
  [{ ID: "sub", AccountRef: "123456789" }],
);
test("only active accounts, independent groups and empty sources", () => {
  assert.deepEqual(sources.map(sourceKey), ["plan/sub", "api/2/1", "api/2/2"]);
  const rows = sources.slice(0, 2).map((Source) => ({
    Source,
    ID: sourceKey(Source) + "/demo",
    Name: "demo",
  }));
  const sizes = (q) => groupModels(sources, rows, q).map((g) => g.items.length);
  assert.deepEqual(sizes(""), [1, 1, 0]);
  assert.deepEqual(sizes("TOKENLINK"), [1, 0]);
  assert.deepEqual(sizes("demo"), [1, 1]);
  assert.deepEqual(sizes("12345678"), [1]);
  assert.deepEqual(sizes(" api/2/1 "), [1]);
  assert.deepEqual(sizes("missing"), []);
});
test("polling does not repeat discovery, enabling and editing do", async () => {
  const calls = [];
  const queue = syncQueue(async (s) => {
    calls.push(sourceKey(s));
  });
  queue.reconcile(sources);
  await setImmediate();
  queue.reconcile(structuredClone(sources));
  assert.deepEqual(calls, sources.map(sourceKey));
  queue.reconcile(sources.slice(1));
  queue.reconcile(sources);
  queue.reconcile(
    sources.map((s) =>
      s.Key === 2 ? { ...s, url: "https://changed.example" } : s,
    ),
  );
  assert.deepEqual(calls.slice(3), ["plan/sub", "api/2/2"]);
});
test("coalesce queued refreshes and discard pending disabled sources", async () => {
  const calls = [];
  let finish;
  const queue = syncQueue(async (s) => {
    calls.push(s.url);
    await new Promise((resolve) => {
      finish = resolve;
    });
  });
  queue.reconcile([sources[0]]);
  queue.refresh(sources[0]);
  queue.refresh({ ...sources[0], url: "latest" });
  assert.equal(calls.length, 1);
  finish();
  await setImmediate();
  assert.deepEqual(calls, [sources[0].url, "latest"]);
  queue.refresh(sources[0]);
  queue.reconcile([]);
  finish();
  await setImmediate();
  assert.equal(calls.length, 2);
});

test("collapse and reopen by source even when discovery replaces the rows", () => {
  const key = sourceKey(sources[0]);
  const other = sourceKey(sources[1]);
  const closed = toggleClosed({}, key);
  assert.equal(closed[key], true);
  assert.equal(!!closed[other], false);
  const refreshed = structuredClone(sources).reverse();
  const same = sourceKey(refreshed.at(-1));
  assert.equal(closed[same], true);
  const both = toggleClosed(closed, other);
  const reopened = toggleClosed(both, same);
  assert.equal(reopened[key], false);
  assert.equal(reopened[other], true);
  assert.equal(both[key], true);
});

test("remote grants stay separate from groups and same-name API models", () => {
  const rows = ["peer/a/api/1/1/demo", "peer/b/api/1/1/demo", "group/demo"].map(
    (ID) => ({
      ID,
      Name: "demo",
      Source: { Provider: 0, Key: 0, Plan: "", Label: ID },
    }),
  );
  const result = groupModels([], rows, "demo");
  assert.equal(result.length, 3);
  assert.deepEqual(result.map((g) => sourceKey(g.source)).sort(), [
    "api/0/0",
    "peer/a",
    "peer/b",
  ]);
});

test("catalog failures distinguish subscription, API, throttling and local reload", () => {
  const auth = syncFailure(new Error("订阅模型目录 HTTP 401"), true);
  assert.equal(auth.account, true);
  assert.match(auth.message, /401.*重新授权/);
  assert.match(
    syncFailure("model discovery HTTP 401", false).message,
    /API 密钥/,
  );
  for (const code of [429, 503]) {
    const issue = syncFailure("订阅模型目录 HTTP " + code, true);
    assert.equal(issue.account, false);
    assert.equal(issue.saved, false);
    assert.match(issue.message, new RegExp(String(code)));
  }
  assert.equal(syncFailure("目录已保存，网关更新失败", false).saved, true);
  for (const reason of [
    "model discovery HTTP 401 private",
    new Error("https://private.example/"),
    { secret: "private" },
  ]) {
    assert.doesNotMatch(syncFailure(reason, false).message, /private/);
  }
});
