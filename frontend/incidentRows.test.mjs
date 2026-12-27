import test from "node:test";
import assert from "node:assert/strict";
import { incidentList, incidentRows } from "./incidentRows.ts";

const row = {
  State: "unknown",
  Count: 1,
  Client: "codex",
  Model: "m",
  Status: 502,
  Kind: "请求失败",
  Outcome: "failure",
  Provider: "-2",
  Project: "p",
  Account: "",
  Reason: "缺少可比证据",
};
test("fold adjacent lookalikes without changing individual samples or order", () => {
  const rows = Array.from({ length: 30 }, (_, i) => ({
    ...row,
    Samples: [String(i)],
  }));
  const folded = incidentRows(rows);
  assert.equal(folded.length, 1);
  assert.deepEqual(folded.flat(), rows);
  assert.deepEqual(incidentRows([]), []);
});
test("folding never crosses a change of visible conditions or a verified group", () => {
  for (const change of [
    { Status: 401 },
    { Similar: true },
    { Title: "收到了网页" },
    { Model: "other" },
    { Client: "cli" },
    { Provider: "1" },
    { Project: "q" },
    { Account: "a" },
    { Kind: "上游异常" },
    { Reason: "另一条原因" },
    { Count: 2 },
    { State: "completed" },
    { State: "failed" },
    { Outcome: "unknown" },
  ]) {
    assert.equal(incidentRows([row, { ...row, ...change }, row]).length, 3);
  }
  for (const change of [
    { Status: undefined },
    { Model: "" },
    { Client: "" },
    { State: "failed" },
  ]) {
    const item = { ...row, ...change };
    assert.equal(incidentRows([item, item]).length, 2);
  }
});

test("本页先看后续仍异常，再看重复失败，保留同级时序和原始分组", () => {
  const groups = [
    { ...row, State: "completed", Count: 12 },
    { ...row, Outcome: "unknown" },
    { ...row, State: "changed" },
    { ...row, Count: 11, Similar: true },
    { ...row, State: "handoff", Count: 2 },
    { ...row, State: "failed" },
    { ...row, Outcome: "canceled", Count: 16 },
  ].map((g, i) => ({ ...g, Samples: ["id-" + i], Last: 100 - i }));
  const before = structuredClone(groups);
  const list = incidentList(groups, true);
  assert.deepEqual(
    list.map(({ items }) => items[0].Samples[0]),
    ["id-5", "id-4", "id-2", "id-3", "id-1", "id-0", "id-6"],
  );
  assert.deepEqual(
    list.map(({ status }) => status),
    [
      "仍有异常",
      "工具交接",
      "条件变化",
      "条件未核实",
      "待核对",
      "后续正常",
      "待核对",
    ],
  );
  assert.deepEqual(
    list.filter((x) => x.first),
    [list[0]],
  );
  assert.equal(list[3].count, "11 次相似失败");
  const recent = incidentList(groups, false);
  assert.deepEqual(
    recent.flatMap((x) => x.items),
    before,
  );
  assert.equal(
    recent.some((x) => x.first),
    false,
  );
  assert.deepEqual(groups, before);
});

test("先折叠再排序，外观相似不能升级成同条件重复或跨过其他组折叠", () => {
  const groups = [
    row,
    row,
    { ...row, State: "completed" },
    row,
    { ...row, Count: 2 },
  ].map((g, i) => ({ ...g, Samples: [String(i)] }));
  const list = incidentList(groups, true);
  assert.equal(list[0].count, "2 次");
  assert.equal(list[1].count, "本页 2 条相似记录");
  assert.equal(list[1].status, "条件未核实");
  assert.deepEqual(
    list.map((x) => x.items.map((g) => g.Samples[0])),
    [["4"], ["0", "1"], ["3"], ["2"]],
  );
});

test("不把已正常、未确认或取消的请求标为优先失败", () => {
  assert.deepEqual(incidentList([], true), []);
  for (const change of [
    { State: "completed", Count: 7 },
    { Outcome: "unknown" },
    { Outcome: "canceled" },
    { Outcome: "success" },
  ]) {
    assert.equal(incidentList([{ ...row, ...change }], true)[0].first, false);
  }
});
