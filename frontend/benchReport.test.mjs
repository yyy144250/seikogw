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

import { readFileSync } from "node:fs";
import { taskName, taskQuestion, patchName, scenario } from "./bench/tasks.ts";
test("教学示例按任务和断言名展示，不依赖列表顺序", () => {
  for (const id of ["stream-stop", "reasoning-effort", "stream-format"]) {
    const example = JSON.parse(
      readFileSync(
        new URL("../benchmarks/" + id + "/example.json", import.meta.url),
      ),
    );
    assert.notEqual(taskName(id), id);
    assert.notEqual(taskQuestion(id), id);
    assert.notEqual(patchName(example.baseline), example.baseline);
    for (const test of Object.keys(example.before).reverse()) {
      assert.notEqual(scenario(test), test.slice(test.indexOf("/") + 1));
    }
  }
  assert.equal(taskName("custom"), "custom");
  assert.match(taskQuestion("stream-stop"), /HTTP 200/);
  assert.match(scenario("TestStopContract/recheck"), /复查/);
});
