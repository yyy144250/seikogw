import test from "node:test";
import assert from "node:assert/strict";
import { copyWeekly, weeklyMarkdown } from "./weeklyCopyText.ts";

const secret = "private-783c5f";
const usage = (n, input = 0) => ({
  Latest: secret,
  Requests: n,
  Known: n,
  Input: input,
  Output: 0,
  FailedCalls: 0,
  Priced: n,
  Cost: 0,
});
const signal = (Key, Kind) => ({
  Key,
  Kind,
  Fact: secret,
  Evidence: secret,
  Action: secret,
});
function sample() {
  const row = {
    Key: secret,
    Label: "/Users/account/repo",
    Before: usage(5, 1000),
    After: { ...usage(10, 8000), FailedCalls: 3, Cost: 4.321, Priced: 6 },
    Tokens: { Delta: 7000, Volume: 1000, PerRequest: 6000 },
  };
  const midnight = (day) => new Date(2026, 2, day).getTime();
  return {
    Period: { Previous: midnight(1), From: midnight(8), Until: midnight(15) },
    Snapshot: 98989898,
    Rows: [row],
    Assigned: row,
    Unassigned: { Before: usage(0), After: usage(2, 0) },
    Active: 1,
    Comparable: 1,
    Signals: [signal(secret, "mean_up"), signal(secret, "failures")],
  };
}

test("Calendar dates include the last local day and exclude the next weekly boundary", () => {
  const r = sample();
  const plain = weeklyMarkdown(r);
  assert.match(plain, /^# AI 开发项目周报/);
  assert.match(
    plain,
    /上期 2026-03-01 至 2026-03-07 → 本期 2026-03-08 至 2026-03-14/,
  );
  assert.match(plain, /未归属（单列） · 无记录 → 2 次请求/);
  const prompt = weeklyMarkdown(r, { agent: true });
  assert.match(prompt, /^请根据下方周报/);
  assert.ok(prompt.endsWith(plain));
  for (const text of [plain, prompt])
    assert.doesNotMatch(text, /计价|金额|\$|4\.321/);
});

test("Project aliases survive signal order changes, raw names and signal prose stay local", () => {
  const r = sample();
  r.Rows.unshift({
    ...r.Rows[0],
    Key: "other-account",
    Before: usage(5, 10000),
  });
  r.Signals.push(
    signal("other-account", "mean_down"),
    signal("missing", "failures"),
    signal(secret, "constructor"),
    signal(secret, secret),
  );
  const text = weeklyMarkdown(r, { agent: true, amounts: true });
  assert.doesNotMatch(
    text,
    /private|783c5f|account|Users|repo|98989898|missing|constructor/,
  );
  assert.match(text, /P2 · 单次平均 Token 上升（200 → 800）/);
  assert.match(text, /P2 · 本期 10 次请求中有 3 次失败/);
  assert.match(text, /P1 · 单次平均 Token 下降（2,000 → 800）/);
  assert.equal(text.match(/次失败。/g)?.length, 1);
  assert.match(text, /已计价 \$0\.00（5\/5 次）/);
  assert.match(text, /已计价 \$4\.321（6\/10 次）/);
});

test("Partial and absent measurements don't support use comparisons, observed zero remains visible", () => {
  const r = sample();
  r.Signals = [signal(secret, "volume_up")];
  assert.match(weeklyMarkdown(r), /请求从 5 次增至 10 次/);
  r.Comparable = 0;
  Object.assign(r.Rows[0].After, { Known: 4, Priced: 0 });
  Object.assign(r.Rows[0].Before, { Known: 0, Priced: 0 });
  const text = weeklyMarkdown(r, { amounts: true });
  assert.match(text, /Token 未知，未计价/);
  assert.match(text, /8,000 Token（仅 4\/10 次计量），未计价/);
  assert.match(text, /未归属.*0 Token/);
  assert.match(text, /暂无足够依据/);
  assert.doesNotMatch(text, /增至|4\.321/);
});

test("Weeks without assigned traffic exclude empty fractions and keep unassigned activity separate", () => {
  const r = sample();
  r.Rows = [];
  r.Active = r.Comparable = 0;
  r.Signals = null;
  r.Assigned = { Before: usage(0), After: usage(0) };
  const text = weeklyMarkdown(r);
  assert.doesNotMatch(text, /0\/0|项目明细|P1/);
  assert.match(text, /已归属 · 无记录 → 无记录/);
  assert.match(text, /未归属（单列） · 无记录 → 2 次请求/);
});

test("A nonzero mean must not disappear when usage is spread over many calls", () => {
  const r = sample();
  r.Rows[0].Before = usage(30000, 0);
  r.Rows[0].After = usage(30000, 1000);
  assert.match(weeklyMarkdown(r), /上升（0 → 0\.033）/);
});

test("Unexpected strings in numeric fields never reach Markdown or the clipboard", async () => {
  const r = sample();
  Object.assign(r.Rows[0].After, {
    Input: secret,
    Cost: secret,
    FailedCalls: secret,
  });
  Object.assign(r.Unassigned.After, { Requests: secret });
  r.Active = r.Comparable = r.Period.From = secret;
  const preview = weeklyMarkdown(r, { agent: true, amounts: true });
  assert.match(preview, /金额未知/);
  assert.doesNotMatch(preview, /private|NaN|undefined|上升/);
  const calls = [];
  assert.equal(
    await copyWeekly(preview, async (t) => {
      calls.push(t);
    }),
    true,
  );
  assert.deepEqual(calls, [preview]);
  assert.equal(await copyWeekly(preview, async () => false), false);
  assert.equal(
    await copyWeekly(preview, async () => {
      throw Error(secret);
    }),
    false,
  );
});
