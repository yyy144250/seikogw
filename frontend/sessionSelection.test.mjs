import assert from "node:assert/strict";
import test from "node:test";
import { sessionAnalysis, toggleSession } from "./sessionSelection.ts";

const choose = (s, key, title = "本机会话", snapshot = 17) =>
  toggleSession(s, snapshot, { key, title });

test("选一个会话仍走原入口，多选按点击顺序，标题只在本机展示", () => {
  const first = choose(undefined, "c");
  const second = choose(first, "a");
  const third = choose(second, "b", "我的项目");
  assert.deepEqual(sessionAnalysis(first).source, {
    Kind: "session",
    Snapshot: 17,
    ID: "c",
  });
  assert.deepEqual(sessionAnalysis(third), {
    source: { Kind: "session", Snapshot: 17, IDs: ["c", "a", "b"] },
    sessionNames: ["本机会话", "本机会话", "我的项目"],
  });
  const removed = choose(third, "a");
  assert.deepEqual(sessionAnalysis(removed).source.IDs, ["c", "b"]);
  assert.deepEqual(sessionAnalysis(choose(removed, "a")).source.IDs, [
    "c",
    "b",
    "a",
  ]);
  assert.equal(choose(first, "c"), undefined);
});

test("跨页保留同一快照，切换快照不混用，缺失快照或标识无法勾选", () => {
  let s = choose(undefined, "page1");
  s = choose(s, "page2");
  assert.deepEqual(sessionAnalysis(s).source.IDs, ["page1", "page2"]);
  const fresh = choose(s, "page3", "新会话", 20);
  assert.deepEqual(sessionAnalysis(fresh).source, {
    Kind: "session",
    Snapshot: 20,
    ID: "page3",
  });
  assert.equal(choose(s, ""), s);
  for (const snapshot of [0, -1, NaN, 1.5, Number.MAX_SAFE_INTEGER + 1])
    assert.equal(choose(s, "d", "标题", snapshot), s);
});

test("最多五个会话，达到上限后仍可取消和重新选择", () => {
  let s;
  for (const key of ["a", "b", "c", "d", "e"]) s = choose(s, key);
  assert.equal(choose(s, "f"), s);
  s = choose(choose(s, "b"), "f");
  assert.deepEqual(sessionAnalysis(s).source.IDs, ["a", "c", "d", "e", "f"]);
});
