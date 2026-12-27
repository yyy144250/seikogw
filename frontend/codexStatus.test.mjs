import test from "node:test";
import assert from "node:assert/strict";
import { codexStatus } from "./codexStatus.ts";

const current = { Connected: true, Current: true, Last: null };
const completed = { ...current, Last: { Outcome: "success", Status: 200 } };

test("only show evidence from the current gateway binding", () => {
  for (const [preview, running, sameAddress, message] of [
    [undefined, true, true, /检查配置/],
    [{ ...completed, Connected: false }, true, true, /未接入/],
    [{ ...completed, Conflict: true }, true, true, /外部更改/],
    [completed, false, false, /端口/],
    [completed, false, true, /网关未启动/],
    [{ ...completed, Current: false }, true, true, /恢复接入/],
  ]) {
    const s = codexStatus(preview, running, sameAddress);
    assert.match(s.configuration, message);
    assert.equal(s.last, undefined);
    assert.equal(s.request, undefined);
    assert.equal(s.result, undefined);
  }
});

test("configuration alone prompts a mode-specific verification step", () => {
  for (const [mode, expected] of [
    [{}, /新建对话/],
    [{ Builtin: true }, /原 OpenAI 对话/],
    [{ Separate: true }, /切换到 SeikoGW/],
    [{ Builtin: true, Switched: true }, /切换到 SeikoGW/],
  ]) {
    const s = codexStatus({ ...current, ...mode }, true, true);
    assert.equal(s.configuration, "已配置");
    assert.equal(s.request, "等待记录");
    assert.equal(s.result, "待确认");
    assert.match(s.hint, expected);
    assert.match(s.hint, /请求结束后自动更新/);
  }
});

test("arrival and response outcome stay independent, including HTTP 200 failures", () => {
  for (const [Outcome, Status, label, failed] of [
    ["success", 200, "响应完成 · HTTP 200", false],
    ["failure", 200, "响应异常 · HTTP 200", true],
    ["unknown", 502, "响应异常 · HTTP 502", true],
    ["unknown", 200, "未确认完成 · HTTP 200", false],
    ["canceled", 499, "已取消 · HTTP 499", false],
    ["canceled", 0, "已取消", false],
  ]) {
    const Last = { Outcome, Status };
    const s = codexStatus({ ...current, Last }, true, true);
    assert.equal(s.last, Last);
    assert.equal(s.request, "已收到");
    assert.equal(s.result, label);
    assert.equal(s.failed, failed);
  }
});
