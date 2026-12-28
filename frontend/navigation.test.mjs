import test from "node:test";
import assert from "node:assert/strict";
import { groups, pages, Page, pageGroup } from "./navigation.ts";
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
import { commands, findCommands, paletteShortcut } from "./navigation.ts";
test("可按数据或操作搜索 AI 分析，选择只打开本地选择器", () => {
  let opened = 0;
  const all = commands(() => assert.fail(), { openAnalysis: () => opened++ });
  for (const term of ["AI 分析", "复制给 Agent", "用我的模型分析", "会话 数据"]) {
    const match = findCommands(all, term, []).find(x => x.id === "analysis");
    assert.ok(match);
    match.run();
  }
  assert.equal(opened, 4);
});
test("命令面板包含隐藏页、已启用扩展和中文别名，历史不能成为操作", () => {
  let result;
  const ext = {
    id: "page:3",
    title: "周报",
    kind: "command",
    owner: "本地助手",
    run: () => {
      result = "report";
    },
  };
  const all = commands(
    (i) => {
      result = i;
    },
    {
      extensions: [ext],
      manageExtensions: () => {
        result = "manage";
      },
    },
  );
  assert.equal(all.length, 18);
  assert.equal(new Set(all.map((c) => c.id)).size, 18);
  for (const [text, expected] of [
    ["质量抽查", 10],
    ["Gateway", 3],
    ["路由组", 0],
    ["用量 Usage", 4],
    ["models", 2],
    ["设置 插件", "manage"],
    ["本地 周报", "report"],
  ]) {
    const match = findCommands(all, text, ["unknown", {}]);
    assert.equal(match.length, 1);
    match[0].run();
    assert.equal(result, expected);
  }
  assert.equal(findCommands(all, "", ["ext:page:3"])[0].title, "周报");
  assert.deepEqual(
    findCommands(
      commands(() => {}),
      "周报",
      ["ext:page:3"],
    ),
    [],
  );
  assert.deepEqual(findCommands(all, "__proto__", {}), []);
});
test("Cmd K 尊重输入法、占用快捷键、弹窗与重复按键", () => {
  const e = { key: "k", metaKey: true };
  assert.ok(paletteShortcut(e, false));
  assert.ok(!paletteShortcut(e, true));
  for (const prop of [
    "repeat",
    "ctrlKey",
    "altKey",
    "shiftKey",
    "defaultPrevented",
    "isComposing",
  ])
    assert.ok(!paletteShortcut({ ...e, [prop]: true }, false));
});

test("标题栏使用固定分组，隐藏入口和网关仍可定位", () => {
  for (const [name, ids] of groups)
    for (const id of ids) assert.equal(pageGroup(id), name);
  assert.equal(pageGroup(Page.settings), "系统");
});

test("report shortcuts open specific tabs without relying on the last visited page", () => {
  const calls = [];
  const all = commands(() => assert.fail(), {
    openReport: (...args) => calls.push(args),
    extensions: [{ id:"x", title:"项目周报", owner:"third", kind:"command", run: () => assert.fail() }],
  });
  for (const [name, page, key, value] of [
    ["项目周报", Page.projects, "projectTab", "项目周报"],
    ["项目健康", Page.projects, "projectTab", "健康分析"],
    ["配置对比", Page.projects, "projectTab", "配置对比"],
    ["AI 应用", Page.usage, "usage.source", "AI 应用"],
    ["请求用途", Page.usage, "usage.source", "请求用途"],
    ["请求记录", Page.usage, "usage.tab", "请求"],
    ["上下文分析", Page.usage, "usage.tab", "上下文"],
  ]) {
    const c = findCommands(all,name,["ext:x"])[0];
    assert.equal(c.title,name);
    c.run();
    assert.equal(calls.at(-1)[0],page);
    assert.equal(calls.at(-1)[1][key],value);
  }
  assert.equal(calls[0][1].weeklyOffset,0);
  assert.equal(calls.at(-1)[1]["usage.source"],"桌面网关");
});
