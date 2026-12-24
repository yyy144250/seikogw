import { checkPool } from "./pool.ts";
import test from "node:test";
import assert from "node:assert/strict";
test("limit status checks, isolate failures, discard cancelled results", async () => {
  let active = 0,
    peak = 0,
    live = true;
  const result = {};
  const run = async (id) => {
    peak = Math.max(++active, peak);
    await Promise.resolve();
    active--;
    if (id === 3) throw Error();
    return "ready";
  };
  await checkPool(
    [...Array(11).keys()],
    run,
    (id, x) => (result[id] = x),
    () => live,
  );
  assert.equal(peak, 4);
  assert.equal(result[3].status, "offline");
  assert.equal(result[10].status, "ready");
  await checkPool(
    [1],
    async () => {
      live = false;
      return "ready";
    },
    () => assert.fail(),
    () => live,
  );
});
