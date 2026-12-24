import test from "node:test";
import assert from "node:assert/strict";
import { duration, reason } from "./bench/report.ts";
test("未测量、异常值与实际零耗时分开", () => {
  assert.notEqual(duration(0), duration());
  assert.equal(duration(-1), duration());
  assert.match(reason("medium protocol_path_differs"), /路径不同/);
});

import { observation } from "./bench/report.ts";
test("区分缺失、未知、转换与档位改变", () => {
  assert.deepEqual(
    ["unset", "unknown", "high", "medium"].map((v) =>
      observation("medium", v, true),
    ),
    ["参数缺失", "未观察到", "参数变化", "协议字段等价转换"],
  );
});
