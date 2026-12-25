import test from "node:test";
import assert from "node:assert/strict";
import { modelReply } from "./modelReply.ts";

const preview = {
  Keys: ["E1", "E2"],
  Links: { E2: "request-a", E99: "stale" },
};
function reply(observation) {
  return [
    "【观察】" + observation,
    "【可能原因】信息不足",
    "【缺失证据】缺少同条件样本",
    "【下一步】核对原请求",
  ].join("\n");
}

function links(r) {
  return r.sections.flatMap((s) =>
    s.parts.flatMap((p) => (p.link ? [p.link] : [])),
  );
}

test("only this preview's request references open locally, aggregate numbers remain plain", () => {
  const answer = reply("声称发生了未经核实的事 [E1][E2]");
  const r = modelReply(answer, preview);
  assert.equal(r.warning, "");
  assert.deepEqual(links(r), ["E2"]);
  assert.equal(
    r.sections[0].parts.map((p) => p.text).join(""),
    "声称发生了未经核实的事 [E1][E2]",
  );
  const changed = modelReply(answer, { Keys: ["E1"], Links: {} });
  assert.deepEqual(links(changed), []);
  assert.match(changed.warning, /无法识别/);
});

test("fabricated and malformed references never fall back to another record", () => {
  const r = modelReply(
    reply("猜测 [E99] [E02] [[E2]] [E1-E2] [__proto__] E2 [e2]"),
    preview,
  );
  assert.deepEqual(links(r), []);
  assert.match(r.warning, /无法识别/);
  assert.match(r.warning, /未引用/);
  const mixed = modelReply(reply("[E2][E3]"), preview);
  assert.deepEqual(links(mixed), ["E2"]);
  assert.match(mixed.warning, /无法识别/);
  assert.match(modelReply(reply("无可用依据"), preview).warning, /未引用/);
});

test("untrusted HTML and URLs remain text, malformed sections get no actions", () => {
  const hostile =
    '<script>fetch("https://example.org")</script> [切换](javascript:run())';
  const r = modelReply(reply(hostile), preview);
  assert.equal(r.sections[0].parts.map((p) => p.text).join(""), hostile);
  assert.deepEqual(links(r), []);
  for (const text of [
    hostile + "[E2]",
    reply("[E2]") + "\nextra",
    reply("[E2]").replace("核对原请求", ""),
    reply("[E2]").replace("可能原因", "工具调用"),
  ]) {
    const bad = modelReply(text, preview);
    assert.match(bad.warning, /无法定位/);
    assert.deepEqual(links(bad), []);
  }
});

test("简短回答和多段分析都可直接读，只有真实样本能打开", () => {
  for (const plain of [
    "这次回答正常结束，没有重试。[E1]",
    "会话 2 消耗更多。[E1]\n先检查输入为何变长。[E2]",
  ]) {
    const r = modelReply(plain, preview);
    assert.equal(r.warning, "");
    assert.equal(r.sections[0].title, "");
    assert.equal(r.sections[0].parts.map((p) => p.text).join(""), plain);
    assert.deepEqual(links(r), plain.includes("E2") ? ["E2"] : []);
  }
  assert.deepEqual(links(modelReply("未证实 [E99] [[E2]]", preview)), []);
  assert.deepEqual(
    links(modelReply("[E2](https://example.invalid)", preview)),
    [],
  );
});
