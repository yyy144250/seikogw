import { previous, diff, partDiff } from "./contextShape.ts";
import test from "node:test";
import assert from "node:assert/strict";
test("select only an unambiguous earlier request in the same scope", () => {
  const a = { Session: "s", At: 2, Task: { ID: "a" }, Client: "cli" };
  const current = { ...a, At: 6 };
  assert.equal(
    previous(
      [
        a,
        { ...a, At: 1 },
        ...["Session", "Task", "Client", "OriginDevice"].map((k) => ({
          ...a,
          [k]: "other",
          At: 4,
        })),
      ],
      current,
    ),
    a,
  );
  assert.equal(previous([a, { ...a }], current), undefined);
  assert.equal(previous([{ At: 1 }], { At: 2 }), undefined);
  assert.equal(diff(0, 4), "+4");
  assert.equal(diff(undefined, 4), "—");
});

test("旧版命令输出可能计入消息，跨版本仅保留口径一致的变化", () => {
  const old = { Messages: 100, Results: 0, Tools: 4, Total: 104 };
  const current = { Version: 1, Messages: 0, Results: 100, Tools: 7, Total: 107 };
  assert.equal(partDiff("Messages", old, current), "—");
  assert.equal(partDiff("Results", current, old), "—");
  assert.equal(partDiff("Results", old, { ...current, Version: 0 }), "+100");
  assert.equal(partDiff("Tools", old, current), "+3");
  assert.equal(partDiff("Total", old, current), "+3");
});
