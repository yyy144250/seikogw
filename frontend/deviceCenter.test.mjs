import assert from "node:assert/strict";
import test from "node:test";
import {
  connection,
  providers,
  sharingSummary,
  invitationHint,
  nextStep,
  quota,
  usageBreakdown,
} from "./deviceCenter.ts";

test("同一服务的多种授权归组，地址相同的不同服务保持独立", () => {
  const data = {
    Sources: { a: "address", b: "address", c: "address" },
    Details: {
      a: { ServiceID: "one" },
      b: { ServiceID: "two" },
      c: { ServiceID: "one" },
    },
  };
  assert.deepEqual(providers(data), [["a", "c"], ["b"]]);
});

test("连接证据有时效，在线、暂停、撤销和恢复分别说明", () => {
  const check = (detail = {}, now = 500_000) =>
    connection({ SeenAt: 450_000, ...detail }, 700, now);
  assert.equal(check(), "近期在线");
  assert.equal(check({}, 600_000), "在线状态未知");
  assert.equal(check({ Paused: true }), "已暂停授权");
  assert.equal(check({ FailedAt: 480_000 }), "暂时无法连接");
  assert.equal(check({ RecoveredAt: 456_000 }), "连接已恢复");
  assert.equal(check({ Revoked: true }), "授权已失效");
  assert.equal(check({ RecoveredAt: 450_000 }, 700_000), "已到期");
  assert.match(nextStep("suspended"), /恢复/);
  assert.match(nextStep("offline"), /私网/);
});

test("仅用邀请用途提示选择，旧版或未知内容保留手选", () => {
  for (const kind of ["model", "review", "tasks", "usage", "other"]) {
    const raw = Buffer.from(JSON.stringify({ Purpose: kind })).toString(
      "base64url",
    );
    assert.equal(invitationHint(raw), kind === "other" ? "" : kind);
  }
  assert.equal(invitationHint("invalid"), "");
  assert.equal(invitationHint("e30"), "");
});

test("只按出口分解，不额外加上发起设备。缺少上报与已知零次分开", () => {
  const data = {
    Local: "a",
    Exits: { a: { Requests: 3 } },
    Origins: { a: { Requests: 10 } },
  };
  assert.deepEqual(usageBreakdown(data), { local: 3, remote: undefined });
  data.Exits.b = { Requests: 0 };
  assert.deepEqual(usageBreakdown(data), { local: 3, remote: 0 });
  data.Exits.b.Requests = 7;
  assert.deepEqual(usageBreakdown(data), { local: 3, remote: 7 });
  assert.match(quota({ Used: null, Limit: 3 }), /未知/);
  assert.match(quota({ Used: 0, Limit: 3 }), /0 \/ 3/);
});

test("首页按共享服务统计近期连接，不把已配对、已暂停或旧记录算作在线", () => {
  const d = {
    Address: "local",
    Sources: { a: "1", b: "1", c: "2", d: "3" },
    Granted: ["a"],
    Details: {
      a: { ServiceID: "one", SeenAt: 470_000 },
      b: { ServiceID: "one", SeenAt: 460_000, RecoveredAt: 460_000 },
      c: { ServiceID: "two", SeenAt: 460_000, Paused: true },
      d: { ServiceID: "three", SeenAt: 330_000 },
    },
    Expires: { a: 550 },
  };
  assert.match(sharingSummary(d, 500_000), /在线 1 \/ 3/);
  assert.match(sharingSummary(d, 610_000), /在线 0 \/ 3/);
  d.Sources = {};
  assert.match(sharingSummary(d, 500_000), /有连接/);
  assert.equal(sharingSummary(d, 610_000), "本机共享中");
  d.ResumeProblem = "error";
  assert.equal(sharingSummary(d, 500_000), "共享待检查");
});
