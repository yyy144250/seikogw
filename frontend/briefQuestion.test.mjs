import test from "node:test";
import assert from "node:assert/strict";
import { questionError, withQuestion } from "./briefQuestion.ts";
import { matchesPlan } from "./analysisPlan.ts";

test("提问只替换默认问题，不改 JSON 或证据，旧问题不能用来确认", () => {
  const p = {
    Text: "默认问题\n范围\n[E1] 会话 1",
    JSON: "{}",
    Keys: ["E1"],
    Links: {},
  };
  const t = { Entry: "a", OutputLimits: [4096] };
  const plan = {
    ID: "a",
    Expires: Date.now() + 10000,
    Target: t,
    OutputLimit: 4096,
    Preview: p,
  };
  const q = "哪段更贵？\n说清楚原因。";
  const next = withQuestion(p, q);
  assert.equal(withQuestion(p, ""), p);
  assert.deepEqual(next, { ...p, Text: q + "\n范围\n[E1] 会话 1" });
  assert.equal(matchesPlan(plan, t, 4096, next), false);
  assert.equal(matchesPlan({ ...plan, Preview: next }, t, 4096, next), true);
});
test("问题按 Unicode 字符计数，超过限制或隐藏控制字符不可发送", () => {
  assert.equal(questionError("😀".repeat(400)), "");
  assert.equal(questionError("两段\n对比\t用量"), "");
  for (const q of ["問".repeat(401), "abc\x00", "abc\u202e", "\udfff"])
    assert.ok(questionError(q));
});
