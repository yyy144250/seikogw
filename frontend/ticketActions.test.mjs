import { test } from "node:test";
import assert from "node:assert/strict";
import { ticketActions, copyTicket } from "./ticketActions.ts";

test("工单仅展示已授权且当前可用的贡献", () => {
  const loaded = {
    state: "active",
    grants: ["request:read-selected"],
    id: "a",
    name: "模板",
    contributes: { actions: [{ id: "ticket", title: "新建" }] },
  };
  const hidden = [
    { ...loaded, grants: null },
    { ...loaded, grants: [] },
    { ...loaded, state: "disabled" },
    { ...loaded, contributes: { actions: null } },
  ];
  assert.deepEqual(ticketActions(null), []);
  assert.deepEqual(ticketActions(hidden), []);
  assert.deepEqual(
    ticketActions([...hidden, loaded, { ...loaded, id: "b" }]).map(
      (x) => x.owner,
    ),
    ["a", "b"],
  );
});
test("工单复制前重新核对权限、内容和当前请求", async () => {
  const writes = [];
  const write = async (t) => {
    writes.push(t);
  };
  let live = true;
  const copy = (read) => copyTicket("本次预览", read, () => live, write);
  assert.equal(await copy(async () => "内容已变化"), false);
  await assert.rejects(
    copy(async () => {
      throw Error("撤销");
    }),
  );
  assert.equal(
    await copy(async () => {
      live = false;
      return "本次预览";
    }),
    false,
  );
  assert.deepEqual(writes, []);
  live = true;
  assert.equal(await copy(async () => "本次预览"), true);
  assert.deepEqual(writes, ["本次预览"]);
});
