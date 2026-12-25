import test from "node:test";
import assert from "node:assert/strict";
import {
  sessionDuration,
  sessionTitle,
  sessionSample,
} from "./sessionCenter.ts";
test("会话时长不把缺失视为零，跨天使用累计小时", () => {
  assert.equal(sessionDuration(10, 10), "时长未知");
  assert.equal(sessionDuration(10, 11), "< 1 秒");
  assert.equal(sessionDuration(1, 90000001), "25 小时 0 分");
  assert.equal(sessionTitle({ Name: "自定义", Key: "id" }), "自定义");
  assert.equal(sessionTitle({ Name: "", Key: "abc123abc" }), "会话 abc123ab");
});

test("会话样本从原快照按 ID 查回，拒绝错误会话、快照和记录", async () => {
  const query = {
    ID: "before-page",
    Session: "session",
    Snapshot: 5000,
    Limit: 1,
  };
  const data = {
    Rows: [{ ID: query.ID, Session: query.Session }],
    Snapshot: query.Snapshot,
  };
  const get = (response) =>
    sessionSample(
      async (q) => {
        assert.deepEqual(q, query);
        return response;
      },
      query.Session,
      query.Snapshot,
      query.ID,
    );
  assert.equal(await get(data), data.Rows[0]);
  for (const change of [
    { Snapshot: 5001 },
    { Rows: [] },
    { Rows: [{ ...data.Rows[0], ID: "other" }] },
    { Rows: [{ ...data.Rows[0], Session: "other" }] },
  ])
    await assert.rejects(() => get({ ...data, ...change }), /会话样本不可用/);
});

import { handoffSummary } from "./sessionCenter.ts";
test("工具交接以配对数量为准，不按展示样本数判断执行结果", () => {
  assert.equal(handoffSummary({}), "缺少可配对的工具记录");
  assert.equal(
    handoffSummary({
      Matched: 8,
      Pending: 2,
      Ambiguous: 1,
      Unattributed: 3,
      Samples: [],
    }),
    "8 次可配对 · 2 次未见回传 · 1 次待核实 · 3 次仅见结果",
  );
});
