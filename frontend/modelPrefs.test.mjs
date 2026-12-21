import test from "node:test";
import assert from "node:assert/strict";
import { visibleModels } from "./modelPrefs.ts";
test("按供应商隔离收藏、隐藏和类别", () => {
  const list = ["a", "tts-1", "b"],
    marks = { '[1,"b"]': "star", '[1,"tts-1"]': "hide" };
  assert.deepEqual(visibleModels(list, 1, marks, "全部"), ["b", "a"]);
  assert.deepEqual(visibleModels(list, 2, marks, "音频"), ["tts-1"]);
  assert.deepEqual(visibleModels(list, 1, marks, "隐藏"), ["tts-1"]);
});
