import test from "node:test";
import assert from "node:assert/strict";
import {
  projectTitle,
  leadingChange,
  displayRows,
  comparison,
  healthQuery,
} from "./projectHealth.ts";
const sample = (n, id = "abc") => ({
  Key: id,
  Label: "demo / " + id,
  Before: { Requests: 1 },
  After: { Requests: 1, Known: 1, Input: n, Output: 20, FailedCalls: 0 },
  Tokens: { Delta: n - 50 },
});
test("Only complete periods compete for growth", () => {
  const rising = sample(100),
    falling = sample(20, "def"),
    unknown = { ...sample(400, "ghi"), Tokens: null };
  assert.equal(leadingChange({ Rows: [unknown] }).covered, 0);
  assert.equal(leadingChange({ Rows: [falling, unknown] }).row, undefined);
  assert.deepEqual(leadingChange({ Rows: [rising, falling, unknown] }), {
    title: "demo 增长最多",
    covered: 2,
    row: rising,
  });
  assert.equal(projectTitle(rising), "demo");
  assert.equal(comparison(unknown), "计量不全");
  assert.equal(comparison(sample(50)), "0");
  assert.equal(
    comparison({ ...rising, Before: { Requests: 0 } }),
    "上期无记录",
  );
  assert.equal(
    comparison({ ...falling, After: { Requests: 0 } }),
    "本期无记录",
  );
});
test("Search and sorting preserve identity and the original leader", () => {
  const rows = [sample(100), sample(0, "def"), sample(200, "ghi")];
  rows[1].After.FailedCalls = 1;
  assert.equal(displayRows(rows, " DEf ", "变化")[0].Key, "def");
  assert.equal(displayRows(rows, "demo", "用量")[0].Key, "ghi");
  assert.equal(displayRows(rows, "", "失败")[0].Key, "def");
  assert.equal(rows[0].Key, "abc");
});
test("Activity reads one side and doesn't mix projects", () => {
  const report = { Period: { Previous: 5, From: 10, Until: 15 }, Snapshot: 23 };
  assert.deepEqual(healthQuery(report, "-"), {
    Outlet: true,
    Snapshot: 23,
    Unassigned: true,
    From: 10,
    Until: 15,
  });
  assert.deepEqual(healthQuery(report, "abc", "before"), {
    Outlet: true,
    Snapshot: 23,
    ProjectID: "abc",
    From: 5,
    Until: 10,
  });
});
import { changeStory, groupQuery } from "./projectHealth.ts";
test("Change explanations use the signed decomposition without implying waste", () => {
  const tokens = (Delta, Volume) =>
    changeStory({
      ...sample(50),
      Tokens: { Delta, Volume, PerRequest: Delta - Volume },
    });
  assert.match(tokens(30, -10), /增加 30 Token，变化主要来自单次平均用量/);
  assert.match(tokens(-30, -60), /减少 30 Token，变化主要来自请求次数/);
  assert.match(tokens(0, -30), /相互抵消/);
  assert.match(tokens(0, 0), /未变化/);
  assert.match(
    changeStory({
      Before: { Requests: 1 },
      After: { Requests: 2 },
      Tokens: { Delta: 0, Volume: 0, PerRequest: 0 },
    }),
    /0 Token，请求次数有变化/,
  );
  assert.match(changeStory({ ...sample(1), Tokens: null }), /缺少计量/);
});
test("Drivers drill down to the source, period and snapshot actually selected", () => {
  const q = {
    Key: "abc",
    Period: { Previous: 10, From: 20, Until: 30 },
    Snapshot: 122,
  };
  assert.deepEqual(groupQuery(q, "Targets", { Key: "m" }, "before"), {
    Outlet: true,
    ProjectID: "abc",
    Target: "m",
    From: 10,
    Until: 20,
    Snapshot: 122,
  });
  assert.deepEqual(groupQuery(q, "Purposes", { Key: "unknown" }, "after"), {
    Outlet: true,
    ProjectID: "abc",
    Purpose: "unknown",
    From: 20,
    Until: 30,
    Snapshot: 122,
  });
});
import { followupState, growthLabel } from "./projectHealth.ts";
test("Don't present a sustained effect when windows are incomplete", () => {
  const full = { Samples: 3 },
    few = { Samples: 2 };
  const f = { Before: full, After: full, Recent: full, State: "sustained" };
  assert.match(followupState(f), /均低于/);
  assert.match(followupState({ ...f, Recent: few }), /后续日期/);
  assert.match(followupState({ ...f, After: few }), /等待调整/);
  assert.match(followupState({ ...f, Before: few }), /不足/);
  assert.match(followupState({ ...f, State: "changed" }), /原样本/);
  assert.match(followupState({ ...f, State: "rebounded" }), /回到/);
  assert.match(followupState({ ...f, State: "other" }), /缺少/);
  assert.match(growthLabel("uncertain"), /证据不足/);
});
