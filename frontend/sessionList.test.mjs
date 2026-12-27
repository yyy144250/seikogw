import test from "node:test";
import assert from "node:assert/strict";
import {
  activeSessionFields,
  sessionFacts,
  sessionSearch,
} from "./sessionList.ts";

test("筛选新会话时只带有效条件，不带联查标识、旧页码或旧快照", () => {
  const q = {
    Request: "request",
    Key: "session",
    Snapshot: 90,
    Offset: 30,
    Search: "  同名  ",
    Issues: true,
    Client: "codex",
    Model: "wide",
    Project: "demo",
  };
  assert.deepEqual(activeSessionFields(q), ["Client", "Model", "Project"]);
  assert.deepEqual(sessionSearch(q), {
    Search: "同名",
    Issues: true,
    Client: "codex",
    Model: "wide",
    Project: "demo",
  });
  assert.deepEqual(sessionSearch({ ...q, Client: "", Issues: false }), {
    Search: "同名",
    Model: "wide",
    Project: "demo",
  });
  assert.deepEqual(
    sessionSearch({ Search: "   ", Snapshot: 10, Offset: 30 }),
    {},
  );
  assert.equal(q.Offset, 30);
});

test("同一会话同时显示失败与未确认，部分上报和部分计价单独标注", () => {
  const r = {
    Count: 7,
    Failed: 2,
    Uncertain: 1,
    Known: 6,
    Tokens: 810,
    Priced: 4,
  };
  assert.deepEqual(sessionFacts(r), {
    issues: "失败 2 · 未确认 1",
    tokens: "部分 810 Token",
    coverage: "4/7 次计价",
  });
  assert.equal(sessionFacts({ ...r, Failed: 0 }).issues, "未确认 1");
  assert.equal(sessionFacts({ ...r, Uncertain: 0 }).issues, "失败 2");
});

test("没有用量证据和真实零值分开，没有失败时不声称会话完成", () => {
  const r = {
    Count: 2,
    Known: 0,
    Tokens: 0,
    Priced: 0,
    Failed: 0,
    Uncertain: 0,
  };
  assert.deepEqual(sessionFacts(r), {
    issues: "",
    tokens: "用量未知",
    coverage: "",
  });
  assert.deepEqual(sessionFacts({ ...r, Known: 2, Priced: 2 }), {
    issues: "",
    tokens: "0 Token",
    coverage: "2/2 次计价",
  });
});
