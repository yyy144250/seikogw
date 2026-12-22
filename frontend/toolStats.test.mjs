import test from "node:test";
import assert from "node:assert/strict";
import { toolStats } from "./toolStats.ts";
test("配对跨请求结果、区分历史携带，跨账号不复用调用编号", () => {
  const a = {
    ID: "a",
    At: 1,
    Session: "s",
    Requested: [{ ID: "x", Name: "run" }],
  };
  const b = {
    At: 2,
    ID: "b",
    Session: "s",
    Tools: [{ ID: "x", Name: "unknown", Bytes: 600 }],
  };
  assert.deepEqual(
    toolStats([
      { ...b, ID: "c", At: 3 },
      b,
      a,
      { ...b, AccountRef: "other" },
    ]).map((t) => [
      t.name,
      t.requests,
      t.results,
      t.bytes,
      t.carried,
      t.example,
    ]),
    [
      ["run", 1, 1, 600, 600, "b"],
      ["unknown", 0, 1, 600, 0, "b"],
    ],
  );
});
