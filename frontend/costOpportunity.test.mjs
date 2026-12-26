import test from "node:test";
import assert from "node:assert/strict";
import {
  copyOpportunity,
  contextTrial,
  opportunityText,
  otherFindings,
} from "./costOpportunity.ts";

const growth = {
  Kind: "input_growth",
  ID: "private-request",
  PreviousID: "private-previous",
  Account: "private-account",
  Session: "private-session",
  Content: "private-log",
  Part: "messages",
  DeltaBytes: 220,
  Hits: 2,
  Samples: 7,
  Before: 380,
  After: 2200,
};

test("携带统计按额外体积显示，不重复乘次数，部分记录注明范围", () => {
  const o = { ...growth, Kind: "tool_carry", Bytes: 8200, Partial: true };
  const text = opportunityText(o);
  assert.ok(text.fact.includes((8200).toLocaleString() + " B"));
  assert.match(text.fact, /2 次请求/);
  assert.match(text.detail, /记录不全.*无法.*重复执行/);
  assert.doesNotMatch(text.fact, /Token|美元/);
  assert.doesNotMatch(
    opportunityText({ ...o, Partial: false }).detail,
    /记录不全/,
  );
});

test("输入增长以相邻请求计数，按明确的结构变化选取下一步", () => {
  const { fact, detail, prompt } = opportunityText(growth);
  assert.match(fact, /380.*Token/);
  assert.match(detail, /7 对.*2 对.*历史消息增加 220 B/);
  assert.match(prompt, /总结/);
  assert.match(
    opportunityText({ ...growth, Part: "tools" }).prompt,
    /按需加载/,
  );
  assert.match(
    opportunityText({ ...growth, Part: "instructions" }).prompt,
    /保留所有适用规则/,
  );
  assert.match(opportunityText({ ...growth, Part: "results" }).prompt, /行号/);
  assert.doesNotMatch(
    opportunityText({ ...growth, DeltaBytes: 0 }).detail,
    /历史消息/,
  );
});

test("缓存展示占比和百分点，不把大小变化断言为原因", () => {
  const o = {
    ...growth,
    Kind: "cache_drop",
    BeforeRate: 0.76,
    AfterRate: 0,
    DeltaBytes: -200,
  };
  const { fact, detail, prompt } = opportunityText(o);
  assert.match(fact, /76.0%.*0.0%/);
  assert.match(detail, /25 个百分点.*减少 200 B.*无法确定原因/);
  assert.match(prompt, /顺序/);
});

test("只复制预览中的固定提示，不带账号、内容、会话或请求标识，失败后可重试", async () => {
  const o = { ...growth, Part: "private-part" };
  assert.equal(
    await copyOpportunity(o, async () => {
      throw Error("private-error");
    }),
    "failed",
  );
  assert.equal(await copyOpportunity(o, async () => false), "failed");
  for (const part of ["private-part", "constructor", "results"]) {
    const input = { ...o, Part: part };
    let value;
    assert.equal(
      await copyOpportunity(input, async (text) => {
        value = text;
      }),
      "done",
    );
    assert.equal(value, opportunityText(input).prompt);
    assert.doesNotMatch(value, /private|constructor|220/);
  }
});

test("已展示的建议及已分组的消耗不再列作其他观察", () => {
  const failure = { Kind: "failed_usage" };
  const drop = { Kind: "cache_drop" };
  const all = [failure, growth, drop];
  assert.deepEqual(otherFindings(all, true, growth), [drop]);
  assert.deepEqual(otherFindings(all, false, drop), [failure, growth]);
  assert.deepEqual(otherFindings(all, false, null), all);
});

test("重复占大头仅建议试验，提示按固定类别选择且不带测量数据", async () => {
  assert.equal(contextTrial(), undefined);
  for (const Part of ["other", "constructor", "private", "__proto__"])
    assert.equal(contextTrial({ Pattern: { Part } }), undefined);
  for (const [Part, phrase] of [
    ["instructions", /保留所有适用规则/],
    ["tools", /按需加载/],
    ["messages", /总结/],
    ["results", /行号/],
  ]) {
    const o = contextTrial({
      Requests: 11,
      Pattern: { Part, Hits: 9, ID: "private" },
    });
    const text = opportunityText(o);
    assert.match(text.fact, /11 次请求里，9 次/);
    assert.match(text.detail, /可能各不相同/);
    assert.match(text.prompt, phrase);
    let copied;
    await copyOpportunity(o, async (s) => { copied = s; });
    assert.equal(copied, text.prompt);
    assert.doesNotMatch(copied, /private|11 次|KiB/);
  }
});
