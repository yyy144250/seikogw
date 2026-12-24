import test from "node:test";
import assert from "node:assert/strict";
import { candidates, compare } from "./comparisonQueue.ts";
const model = (Provider, Upstream = "x") => ({
  ID: "api/" + Provider + "/1/" + Upstream,
  Source: { Provider },
  Upstream,
  Chat: true,
});
test("only compare exact visible Chat models with distinct providers", async () => {
  const a = model(1),
    b = model(2),
    c = model(3, "X");
  const choices = candidates([
    c,
    a,
    b,
    { ...a, Hidden: true },
    { ...a, ID: "peer/x" },
    { ...a, Chat: false },
  ]);
  assert.deepEqual(choices, [
    ["x", [a, b]],
    ["X", [c]],
  ]);
  for (const list of [[a, a], [a, c], [1, 2, 3, 4, 5].map((x) => model(x))])
    await assert.rejects(
      compare(list, assert.fail, assert.fail, new AbortController().signal),
    );
});
test("isolate one failure and stop before the next request", async () => {
  const ctl = new AbortController(),
    calls = [],
    results = [];
  await compare(
    [model(1), model(2), model(3)],
    async (id) => {
      calls.push(id);
      if (calls.length === 1) throw Error("offline");
      ctl.abort();
      return "ok";
    },
    (_, v) => results.push(v),
    ctl.signal,
  );
  assert.equal(calls.length, 2);
  assert.deepEqual(results, ["检查中…", "Error: offline", "检查中…", "ok"]);
});
