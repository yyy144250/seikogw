import test from "node:test";
import assert from "node:assert/strict";
import { groups, pages, Page } from "./navigation.ts";
test("每个入口只出现一次，设置留在顶栏", () => {
  const ids = groups.flatMap(([, list]) => list);
  assert.deepEqual(
    ids.slice().sort((a, b) => a - b),
    Object.values(Page).filter((id) => id !== Page.settings),
  );
  assert.ok(ids.every((id) => pages[id]));
  assert.ok(groups[1][1].includes(Page.bench));
});
