import test from "node:test";
import assert from "node:assert/strict";
import { waste } from "./waste.ts";
test("优先显示重复结果，忽略小幅增长", () =>
  assert.deepEqual(
    waste([
      { Growth: 4096, RepeatedBytes: 0 },
      { Growth: 12, RepeatedBytes: 0 },
      { Growth: 0, RepeatedBytes: 24 },
    ]).map((r) => r.Growth),
    [0, 4096],
  ));
