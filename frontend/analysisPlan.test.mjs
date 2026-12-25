import test from "node:test";
import assert from "node:assert/strict";
import {
  analysisChoice,
  resolveChoice,
  matchesPlan,
  enqueuePreview,
} from "./analysisPlan.ts";

const a = {
  Entry: "api/1/1/t",
  Host: "https://example.invalid",
  Provider: "demo",
  Account: "left",
  Model: "t",
  OutputLimits: [1024, 4096, 8192],
  MaxOutput: 4096,
};
const b = { ...a, Entry: "api/1/2/t", Account: "right" };
const preview = { Text: "summary", Keys: ["E1"], Links: { E1: "one" } };
test("首次不代选多账号，单账号可预填，同名模型按账号和主机恢复", () => {
  assert.equal(resolveChoice([]), undefined);
  assert.equal(resolveChoice([b, a]), undefined);
  assert.deepEqual(resolveChoice([a]), { target: a, limit: 4096 });
  const choice = analysisChoice(a, 8192);
  assert.deepEqual(resolveChoice([b, a], choice), { target: a, limit: 8192 });
  for (const next of [
    b,
    { ...a, Host: "https://new.invalid" },
    { ...a, Model: "t2" },
    { ...a, Account: "new" },
  ]) {
    assert.equal(resolveChoice([next], choice), undefined);
  }
  const small = { ...a, OutputLimits: [512], MaxOutput: 512 };
  assert.deepEqual(resolveChoice([small], choice), {
    target: small,
    limit: 512,
  });
  assert.deepEqual(resolveChoice([a], analysisChoice(a, 1500)), {
    target: a,
    limit: 1024,
  });
  assert.equal(resolveChoice([a], analysisChoice(small, 512)), undefined);
});
test("自动预览必须与用户看到的目标、价格、内容、输出上限完全一致", () => {
  const p = {
    ID: "one",
    Expires: Date.now() + 10000,
    Target: a,
    OutputLimit: 4096,
    Preview: preview,
  };
  assert.ok(matchesPlan(p, a, 4096, preview));
  for (const patch of [
    { ID: "" },
    { Expires: 0 },
    { Target: b },
    { Target: { ...a, Quote: "new" } },
    { Preview: { ...preview, Text: "other" } },
    { OutputLimit: 8192 },
  ])
    assert.ok(!matchesPlan({ ...p, ...patch }, a, 4096, preview));
  assert.ok(!matchesPlan({ ...p, OutputLimit: 5000 }, a, 5000, preview));
});
test("快速切换档位时，旧预览不能在新预览之后覆盖唯一的待确认编号", async () => {
  const events = [];
  let finish;
  const first = enqueuePreview(async () => {
    await new Promise((done) => {
      finish = done;
    });
    events.push("old");
  });
  const last = enqueuePreview(async () => {
    events.push("new");
  });
  await Promise.resolve();
  assert.deepEqual(events, []);
  finish();
  await Promise.all([first, last]);
  assert.deepEqual(events, ["old", "new"]);
});
