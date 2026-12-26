import test from "node:test";
import assert from "node:assert/strict";
import {
  coachTips,
  coachPrompt,
  copyCoach,
  targetLabel,
} from "./contextCoach.ts";
import { jsonSize } from "./contextMetrics.ts";

const fixture = {
  Requests: 6,
  Coach: [
    { Kind: "carry", Target: "results", Carrier: 1 },
    { Kind: "spike", Target: "messages" },
    { Kind: "recurring", Target: "instructions" },
  ],
  Growth: {
    Spike: {
      Index: 3,
      Delta: 65536,
      Before: 4096,
      After: 69632,
      State: "sustained",
      Followups: 2,
    },
  },
  Repeated: [
    {},
    {
      Bytes: 65536,
      RepeatedBytes: 196608,
      Repeats: 3,
      Name: "PRIVATE-TOOL",
      FirstID: "PRIVATE-FIRST",
      RepeatID: "PRIVATE-LAST",
    },
  ],
  Pattern: { Part: "instructions", Hits: 4 },
  Partial: true,
};

test("从本地证据生成建议和交接指令，不带工具名和样本链接", async () => {
  const tips = coachTips(fixture, jsonSize);
  assert.equal(tips.length, 3);
  const [a, b, c] = tips;
  assert.deepEqual(a.links, ["PRIVATE-FIRST", "PRIVATE-LAST"]);
  assert.match(a.title, /又带了 3 次/);
  assert.match(a.evidence, /记录不全.*64 KiB.*192 KiB/);
  assert.equal(b.index, 3);
  assert.match(b.evidence, /消息与输入.*两次/);
  assert.match(c.title, /6.*4.*指令/);
  for (const t of tips)
    for (const mode of [true, false]) {
      const text = coachPrompt(t, mode);
      assert.doesNotMatch(text, /PRIVATE|节省|工具调用了/);
      assert.equal(text.includes("交接摘要"), mode);
      let sent = [];
      assert.equal(
        await copyCoach(text, async (s) => {
          sent.push(s);
        }),
        true,
      );
      assert.deepEqual(sent, [text]);
    }
  assert.equal(await copyCoach("a", async () => false), false);
  assert.equal(
    await copyCoach("a", async () => {
      throw Error("denied");
    }),
    false,
  );
});
test("仅在整段会话里跳转，回落和证据不足不会建议直接修改设置", () => {
  for (const [state, pattern] of [
    ["reverted", /暂时不用/],
    ["uncertain", /先照常/],
  ]) {
    const day = coachTips(
      {
        ...fixture,
        Growth: { Spike: { ...fixture.Growth.Spike, State: state } },
      },
      jsonSize,
      true,
    )[1];
    assert.equal(day.index, undefined);
    assert.match(day.title, /今天第 3 次/);
    assert.match(day.action, pattern);
  }
});
test("忽略旧数据、未知信号、非法数值和越界样本", () => {
  assert.deepEqual(coachTips(undefined, jsonSize), []);
  assert.deepEqual(coachTips({ ...fixture, Coach: null }, jsonSize), []);
  assert.deepEqual(
    coachTips(
      {
        ...fixture,
        Repeated: [],
        Growth: null,
        Pattern: { Part: "instructions", Hits: "private" },
      },
      jsonSize,
    ),
    [],
  );
  for (const key of ["toString", "__proto__", "constructor", "PRIVATE", ""]) {
    assert.equal(targetLabel(key), undefined);
    assert.deepEqual(
      coachTips(
        {
          ...fixture,
          Coach: [{ Kind: "recurring", Target: key }],
          Pattern: { Part: key, Hits: 4 },
        },
        jsonSize,
      ),
      [],
    );
  }
});
