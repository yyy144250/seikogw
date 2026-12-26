import test from "node:test";
import assert from "node:assert/strict";
import {
  noticeWeek,
  showWeek,
  mutedWeek,
  muteWeek,
  reportBoundary,
} from "./weeklyNotice.ts";
test("Reminder rolls at local Monday midnight, including year and clock changes", () => {
  for (const monday of [
    new Date(2026, 0, 5),
    new Date(2026, 2, 9),
    new Date(2026, 10, 2),
  ]) {
    const w = +monday;
    assert.equal(noticeWeek(w), w);
    assert.notEqual(noticeWeek(w - 1), w);
    const sunday = new Date(w);
    sunday.setDate(sunday.getDate() + 6);
    sunday.setHours(23, 59);
    assert.equal(noticeWeek(+sunday), w);
  }
});
test("Stale, absent, inactive and muted weeks stay quiet. Next week reopens", () => {
  const p = { Until: 10, Active: 2, Fact: "private name", Count: 4 };
  assert.ok(showWeek(p, 10, 0));
  assert.ok(!showWeek(p, 20, 0));
  assert.ok(!showWeek({ ...p, Active: 0 }, 10, 0));
  assert.ok(!showWeek(undefined, 10, 0));
  const writes = [];
  globalThis.localStorage = {
    getItem: () => writes.at(-1)?.[1],
    setItem: (...a) => writes.push(a),
  };
  muteWeek(p.Until);
  assert.deepEqual(writes, [["seiko.projectWeekly.mutedUntil", "10"]]);
  assert.ok(!showWeek(p, 10, mutedWeek()));
  assert.ok(showWeek({ ...p, Until: 20 }, 20, mutedWeek()));
  delete globalThis.localStorage;
  muteWeek(20);
  assert.equal(mutedWeek(), 20);
});
test("The rolling report expires daily and a closed week only changes on Monday", () => {
  const monday = +new Date(2026, 0, 5);
  const tuesday = +new Date(2026, 0, 6);
  assert.equal(reportBoundary(tuesday, false), monday);
  assert.equal(reportBoundary(tuesday, true), tuesday);
  assert.equal(reportBoundary(tuesday - 1, true), monday);
  assert.notEqual(reportBoundary(monday - 1, false), monday);
});
