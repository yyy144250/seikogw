import test from "node:test";
import assert from "node:assert/strict";
import { duration, reason } from "./bench/report.ts";
test("未测量、异常值与实际零耗时分开", () => {
  assert.notEqual(duration(0), duration());
  assert.equal(duration(-1), duration());
  assert.match(reason("medium protocol_path_differs"), /路径不同/);
});
