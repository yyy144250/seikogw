import test from "node:test";
import assert from "node:assert/strict";
import { opportunities } from "./optimization.ts";
test("增长与缓存建议只比较同一会话、模型和账号的已知用量", () => {
  const a = {
    Session: "s",
    Model: "m",
    AccountRef: "a",
    Known: true,
    Status: 200,
    Input: 6000,
    Cached: 5500,
    At: 1,
  };
  const b = { ...a, ID: "b", At: 2, Input: 12000, Cached: 100 };
  assert.deepEqual(
    opportunities([b, a]).map((x) => x.type),
    ["输入增长", "缓存下降"],
  );
  for (const patch of [
    { Model: "n" },
    { AccountRef: "b" },
    { Session: "z" },
    { Known: false },
    { Status: 502 },
  ])
    assert.equal(opportunities([a, { ...b, ...patch }]).length, 0);
  assert.equal(opportunities([a, { ...b, Cached: 0 }]).length, 1);
  assert.equal(opportunities([a, { ...b, Cached: 0, CacheReported:true }]).length, 2);
});
