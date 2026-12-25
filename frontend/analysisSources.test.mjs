import test from "node:test";
import assert from "node:assert/strict";
import { analysisSources } from "./analysisSources.ts";

test("打开分析只读取当前分类，预览引用选中请求的 ID 和固定快照", async () => {
  const rows = await analysisSources(
    {
      async Activity(q) {
        assert.equal(q.Outlet, true);
        assert.equal(q.Limit, 12);
        assert.ok(q.From > 0);
        return {
          Snapshot: 13,
          Rows: [
            { ID: "a", Model: "private" },
            { ID: "b", Path: "local" },
            { ID: "c", RelayOnly: true },
            { ID: "" },
          ],
        };
      },
    },
    "request",
  );
  assert.deepEqual(
    rows.map((r) => r.source),
    [{ Kind: "request", ID: "a", Snapshot: 13 }],
  );
});

test("同名会话按稳定标识选取，线路沿用健康报告两期范围，排除仅主动探测的线路", async () => {
  const reader = {
    async Sessions() {
      return {
        Snapshot: 5,
        Rows: [
          { Key: "a", Name: "同名" },
          { Key: "b", Name: "同名" },
        ],
      };
    },
    async ProviderHealth(days) {
      assert.equal(days, 7);
      return {
        Snapshot: 7,
        From: 100,
        Until: 200,
        Lines: [0, 2].map((n) => ({
          Provider: 1,
          Model: "m",
          Current: { Requests: 0 },
          Previous: { Requests: n },
        })),
      };
    },
  };
  const sessions = await analysisSources(reader, "session");
  assert.deepEqual(sessions[1].source, {
    Kind: "session",
    ID: "b",
    Snapshot: 5,
  });
  const lines = await analysisSources(reader, "quality");
  assert.deepEqual(
    lines.map((x) => x.source),
    [
      {
        Kind: "quality",
        Snapshot: 7,
        Provider: 1,
        Model: "m",
        From: 100,
        Until: 200,
      },
    ],
  );
});

test("空数据库不生成样例数据或默认选择", async () => {
  const empty = async () => ({ Rows: null, Lines: null, Snapshot: 0 });
  for (const kind of ["request", "session", "quality"]) {
    assert.deepEqual(
      await analysisSources(
        { Activity: empty, Sessions: empty, ProviderHealth: empty },
        kind,
      ),
      [],
    );
  }
});
