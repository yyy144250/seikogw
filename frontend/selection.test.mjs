import test from "node:test";
import assert from "node:assert/strict";
import { batch, move, codexAdditions } from "./selection.ts";
test("group toggles preserve selections elsewhere and respect order", () => {
  const a = ["x", "y"];
  assert.deepEqual(batch(a, ["y", "z"]), ["x", "y", "z"]);
  assert.deepEqual(batch(a, ["y"]), ["x"]);
  assert.deepEqual(move(a, 1, -1), ["y", "x"]);
  assert.deepEqual(move(a, 0, -1), a);
  assert.deepEqual(a, ["x", "y"]);
});

test("Codex subscription shortcuts only append selectable models from the chosen account", () => {
  const model = (ID, Plan) => ({
    ID,
    Source: { Plan, Label: "ChatGPT" },
    Responses: true,
    Hidden: false,
  });
  const ids = ["api/demo", "a/old"];
  const plans = codexAdditions(
    [
      model("api/demo", ""),
      model("a/old", "a"),
      model("a/demo", "a"),
      model("b/demo", "b"),
      { ...model("a/hidden", "a"), Hidden: true },
      { ...model("a/chat", "a"), Responses: false },
    ],
    ids,
  );
  assert.equal(plans.size, 2);
  assert.deepEqual(
    [...ids, ...plans.get("a").ids],
    ["api/demo", "a/old", "a/demo"],
  );
  assert.deepEqual(plans.get("b").ids, ["b/demo"]);
});
