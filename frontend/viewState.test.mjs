import test from "node:test";
import assert from "node:assert/strict";
import {
  visit,
  backShortcut,
  pickerBounds,
  resumeCursor,
} from "./viewState.ts";

test("page return ignores repeated clicks and does not bounce between reciprocal links", () => {
  let trail = visit([], 12, 4);
  assert.deepEqual(trail, [12]);
  assert.equal(visit(trail, 4, 4), trail);
  trail = visit(trail, 4, 6);
  assert.deepEqual(visit(trail, 6, 4), [12]);
  for (let i = 0; i < 100; i++) trail = visit(trail, i, i + 1);
  assert.equal(trail.length, 24);
  assert.equal(trail.at(-1), 99);
});
test("command back respects focused fields, modal scope, key composition and repeat", () => {
  const e = { key: "[", metaKey: true };
  assert.equal(backShortcut(e, false), true);
  assert.equal(backShortcut(e, true), false);
  for (const altered of [
    { metaKey: false },
    { key: "]" },
    { altKey: true },
    { ctrlKey: true },
    { isComposing: true },
    { repeat: true },
    { defaultPrevented: true },
  ]) {
    assert.equal(backShortcut({ ...e, ...altered }, false), false);
  }
});
test("gateway paging retains only the cursor of a matching non-initial page", () => {
  const saved = { scope: "today", offset: 1000, snapshot: 7819 };
  assert.deepEqual(resumeCursor(saved, "today"), saved);
  assert.deepEqual(resumeCursor(saved, "week"), {
    scope: "week",
    offset: 0,
    snapshot: 0,
  });
  assert.equal(resumeCursor({ ...saved, offset: 0 }, "today").snapshot, 0);
  assert.equal(resumeCursor(undefined, "today").offset, 0);
});
for (const [width, height] of [
  [900, 640],
  [1140, 780],
  [1440, 900],
]) {
  test(`picker visible within ${width}×${height} regardless of scroll and trigger alignment`, () => {
    for (const top of [0, 48, height / 2 - 19, height - 75, height - 38]) {
      for (const right of [100, width / 2, width]) {
        const b = pickerBounds({ top, bottom: top + 38, right }, width, height);
        const h = parseFloat(b.maxHeight),
          w = parseFloat(b.width),
          x = parseFloat(b.left);
        const y =
          b.top === "50%"
            ? (height - h) / 2
            : b.top === "auto"
              ? height - parseFloat(b.bottom) - h
              : parseFloat(b.top);
        assert.ok(h >= 320 && h <= 560);
        assert.ok(x >= 12 && x + w <= width - 12);
        assert.ok(y >= 12 && y + h <= height - 12);
      }
    }
  });
}
