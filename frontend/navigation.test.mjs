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
import { sidebarGroups, related, optionalPages } from "./navigation.ts";

test("保留旧页面标识，九个常用入口和左下角网关不重复", () => {
  assert.deepEqual(Page, {
    routes: 0,
    providers: 1,
    models: 2,
    gateway: 3,
    usage: 4,
    clients: 5,
    accounts: 6,
    settings: 7,
    tasks: 8,
    devices: 9,
    health: 10,
    bench: 11,
    home: 12,
    diagnostics: 13,
    projects: 14,
    sessions: 15,
  });
  assert.deepEqual(sidebarGroups(), [
    ["工作台", [12, 5, 15]],
    ["项目", [14, 8]],
    ["资源", [1, 2]],
    ["记录", [4, 13]],
  ]);
  assert.deepEqual(
    new Set(Object.values(related).flat()),
    new Set(optionalPages),
  );
  assert.deepEqual(
    sidebarGroups([...optionalPages, Page.gateway, Page.health]),
    groups.map(([name, ids]) => [name, ids.filter((i) => i !== Page.gateway)]),
  );
});

import { readPins, extensionPages } from "./navigation.ts";
test("损坏或过期的侧栏偏好无法新增内置页或复活停用扩展", () => {
  for (const raw of [null, "", "[", "{}", '{"pins":[0]}'])
    assert.deepEqual(readPins(raw), []);
  const pins = readPins(
    '[0,0,"0",3,100,null,true,"","vendor.id/page","vendor.id/command"]',
  );
  assert.deepEqual(pins, [0, "0", "vendor.id/page", "vendor.id/command"]);
  assert.equal(sidebarGroups(pins).flatMap(([, ids]) => ids).length, 10);
  const entries = [
    { kind: "page", id: "vendor.id/page" },
    { kind: "page", id: "other/page" },
    { kind: "command", id: "vendor.id/command" },
  ];
  assert.deepEqual(extensionPages(entries, pins), [entries[0]]);
  assert.deepEqual(extensionPages([], pins), []);
  assert.deepEqual(extensionPages(entries), entries.slice(0, 2));
  assert.deepEqual(readPins(JSON.stringify(pins)), pins);
});
