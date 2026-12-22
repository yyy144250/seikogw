import test from "node:test";
import assert from "node:assert/strict";
import { batch, move } from "./selection.ts";
test("group toggles preserve selections elsewhere and respect order", () => {
  const a = ["x", "y"];
  assert.deepEqual(batch(a, ["y", "z"]), ["x", "y", "z"]);
  assert.deepEqual(batch(a, ["y"]), ["x"]);
  assert.deepEqual(move(a, 1, -1), ["y", "x"]);
  assert.deepEqual(move(a, 0, -1), a);
  assert.deepEqual(a, ["x", "y"]);
});
