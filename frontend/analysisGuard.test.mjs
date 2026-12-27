import test from "node:test";
import assert from "node:assert/strict";
import { createAnalysisGuard } from "./analysisGuard.ts";

test("预览和结果可关闭，仅在确认期间拦截关闭，无自动重发或取消", () => {
  const guard = createAnalysisGuard();
  const events = [];
  const close = () => events.push("close");
  const blocked = () => events.push("blocked");
  guard.dismiss(close);
  assert.equal(guard.start("", blocked), false);
  assert.equal(guard.start("first", blocked), true);
  assert.equal(guard.start("first", blocked), false);
  assert.equal(guard.start("second", blocked), false);
  guard.dismiss(close);
  guard.finish("second");
  guard.dismiss(close);
  guard.finish("first");
  assert.deepEqual(events, ["close", "blocked", "blocked"]);
  guard.dismiss(close);
  assert.equal(events.at(-1), "close");
});

test("显式取消只发送一次，确认返回前即使取消已送达仍保留面板", async () => {
  const guard = createAnalysisGuard();
  const sent = [];
  const send = async (id) => {
    sent.push(id);
  };
  guard.start("run", () => {});
  await guard.cancel("other", send, assert.fail);
  await Promise.all([
    guard.cancel("run", send, assert.fail),
    guard.cancel("run", send, assert.fail),
  ]);
  guard.dismiss(assert.fail);
  await guard.cancel("run", send, assert.fail);
  guard.finish("run");
  await guard.cancel("run", send, assert.fail);
  assert.deepEqual(sent, ["run"]);
  let closed = false;
  guard.dismiss(() => {
    closed = true;
  });
  assert.ok(closed);
});

test("取消失败可以重试，过期的取消反馈不能影响下一次确认", async () => {
  const guard = createAnalysisGuard();
  let failures = 0;
  const fail = () => {
    failures++;
  };
  guard.start("first", () => {});
  await guard.cancel(
    "first",
    async () => {
      throw Error();
    },
    fail,
  );
  assert.equal(failures, 1);
  guard.dismiss(assert.fail);
  let reject;
  const retry = guard.cancel(
    "first",
    () =>
      new Promise((_, fail) => {
        reject = fail;
      }),
    fail,
  );
  guard.finish("first");
  assert.equal(
    guard.start("second", () => {}),
    true,
  );
  reject(Error());
  await retry;
  assert.equal(failures, 1);
  guard.finish("first");
  guard.dismiss(assert.fail);
  const other = createAnalysisGuard();
  let closed = false;
  other.dismiss(() => {
    closed = true;
  });
  assert.ok(closed);
});
